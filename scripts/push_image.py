#!/usr/bin/env python3
"""
Docker Registry 镜像推送工具
支持 HTTP 协议的本地 Registry
"""

import os
import sys
import json
import tarfile
import hashlib
import requests
import gzip
from pathlib import Path
from typing import Dict, List, Tuple, Optional
import subprocess

class DockerRegistryPusher:
    def __init__(self, registry_url: str = "https://registry.aizcspace.com"):
        self.registry_url = registry_url.rstrip('/')
        self.session = requests.Session()
        self.session.headers.update({
            'Accept': 'application/vnd.docker.distribution.manifest.v2+json'
        })

    def get_image_manifest(self, image_name: str, tag: str = "latest") -> Optional[Dict]:
        """获取本地镜像的 manifest"""
        try:
            # 使用 docker inspect 获取镜像信息
            result = subprocess.run(
                ['docker', 'inspect', f'{image_name}:{tag}'],
                capture_output=True,
                text=True,
                check=True
            )
            return json.loads(result.stdout)[0]
        except subprocess.CalledProcessError as e:
            print(f"Error inspecting image: {e}")
            return None
        except json.JSONDecodeError as e:
            print(f"Error parsing JSON: {e}")
            return None

    def get_image_layers(self, image_id: str) -> List[Dict]:
        """获取镜像的所有层"""
        try:
            result = subprocess.run(
                ['docker', 'history', '--no-trunc', '--format', '{{.ID}}', image_id],
                capture_output=True,
                text=True,
                check=True
            )
            layers = []
            for line in result.stdout.strip().split('\n'):
                if line and line != '<missing>':
                    layers.append({'id': line})
            return layers
        except subprocess.CalledProcessError as e:
            print(f"Error getting image history: {e}")
            return []

    def save_image(self, image_name: str, tag: str, output_path: str) -> bool:
        """保存镜像为 tar 文件"""
        try:
            print(f"Saving image {image_name}:{tag} to {output_path}...")
            subprocess.run(
                ['docker', 'save', '-o', output_path, f'{image_name}:{tag}'],
                check=True
            )
            return True
        except subprocess.CalledProcessError as e:
            print(f"Error saving image: {e}")
            return False

    def push_image(self, local_image: str, remote_repo: str, tag: str = "latest") -> bool:
        """
        推送镜像到 Registry

        Args:
            local_image: 本地镜像名 (如: gaas-platform-backend)
            remote_repo: 远程仓库路径 (如: gaas/gateway)
            tag: 镜像标签
        """
        print(f"\n{'='*60}")
        print(f"Pushing {local_image}:{tag} -> {self.registry_url}/{remote_repo}:{tag}")
        print(f"{'='*60}\n")

        # 1. 保存镜像到临时文件
        temp_tar = f"/tmp/docker_push_{local_image.replace('/', '_')}_{tag}.tar"

        if not self.save_image(local_image, tag, temp_tar):
            return False

        try:
            # 2. 解压 tar 文件
            print("Extracting image layers...")
            extract_dir = f"/tmp/docker_push_{local_image.replace('/', '_')}_{tag}"
            os.makedirs(extract_dir, exist_ok=True)

            with tarfile.open(temp_tar, 'r') as tar:
                tar.extractall(extract_dir)

            # 3. 读取 manifest
            manifest_path = os.path.join(extract_dir, 'manifest.json')
            with open(manifest_path, 'r') as f:
                manifests = json.load(f)

            manifest = manifests[0]
            config_file = manifest['Config']
            layers = manifest['Layers']

            print(f"Found {len(layers)} layers to push")

            # 4. 推送配置
            config_path = os.path.join(extract_dir, config_file)
            config_digest = self._push_blob(remote_repo, config_path)
            if not config_digest:
                print("Failed to push config")
                return False

            # 5. 推送每一层
            layer_digests = []
            for i, layer in enumerate(layers):
                print(f"\nPushing layer {i+1}/{len(layers)}: {layer}")
                layer_path = os.path.join(extract_dir, layer)
                layer_digest = self._push_blob(remote_repo, layer_path)
                if not layer_digest:
                    print(f"Failed to push layer {layer}")
                    return False
                layer_digests.append(layer_digest)

            # 6. 创建并推送 manifest
            print("\nCreating manifest...")
            manifest_obj = self._create_manifest(config_digest, layer_digests, config_file)

            print(f"Pushing manifest to {remote_repo}:{tag}...")
            if not self._push_manifest(remote_repo, tag, manifest_obj):
                print("Failed to push manifest")
                return False

            print(f"\n✅ Successfully pushed {local_image}:{tag} to {self.registry_url}/{remote_repo}:{tag}")
            return True

        except Exception as e:
            print(f"Error pushing image: {e}")
            import traceback
            traceback.print_exc()
            return False
        finally:
            # 清理临时文件
            import shutil
            if os.path.exists(temp_tar):
                os.remove(temp_tar)
            if os.path.exists(extract_dir):
                shutil.rmtree(extract_dir, ignore_errors=True)

    def _push_blob(self, repo: str, blob_path: str) -> Optional[str]:
        """推送 blob 到 registry"""
        # 计算 digest
        sha256_hash = hashlib.sha256()
        with open(blob_path, 'rb') as f:
            for chunk in iter(lambda: f.read(8192), b''):
                sha256_hash.update(chunk)
        digest = f"sha256:{sha256_hash.hexdigest()}"

        # 检查 blob 是否已存在
        check_url = f"{self.registry_url}/v2/{repo}/blobs/{digest}"
        try:
            resp = self.session.head(check_url, timeout=10)
            if resp.status_code == 200:
                print(f"  Blob {digest[:19]}... already exists")
                return digest
        except requests.RequestException as e:
            print(f"  Warning: Could not check blob existence: {e}")

        # 上传 blob
        # 1. 获取上传 URL
        upload_url = f"{self.registry_url}/v2/{repo}/blobs/uploads/"
        try:
            resp = self.session.post(upload_url, timeout=10)
            if resp.status_code not in [202, 201]:
                print(f"  Failed to initiate upload: {resp.status_code}")
                return None

            upload_location = resp.headers.get('Location')
            if not upload_location:
                print("  No upload location in response")
                return None

            # 2. 上传 blob 数据
            if not upload_location.startswith('http'):
                upload_location = self.registry_url + upload_location

            # 添加 digest 参数
            separator = '&' if '?' in upload_location else '?'
            upload_location = f"{upload_location}{separator}digest={digest}"

            size = os.path.getsize(blob_path)
            print(f"  Uploading {size} bytes...")

            with open(blob_path, 'rb') as f:
                resp = self.session.put(
                    upload_location,
                    data=f,
                    headers={'Content-Type': 'application/octet-stream'},
                    timeout=300
                )

            if resp.status_code not in [201, 202, 204]:
                print(f"  Failed to upload blob: {resp.status_code}")
                print(f"  Response: {resp.text[:200]}")
                return None

            print(f"  Uploaded {digest[:19]}...")
            return digest

        except requests.RequestException as e:
            print(f"  Error uploading blob: {e}")
            return None

    def _create_manifest(self, config_digest: str, layer_digests: List[str], config_file: str) -> Dict:
        """创建 Docker manifest V2"""
        # 读取配置获取架构信息
        config_size = os.path.getsize(config_file) if os.path.exists(config_file) else 0

        layers = []
        for digest in layer_digests:
            # 从 tar 中提取层大小
            layer_size = 0
            layer_path = None
            if os.path.exists(config_file):
                base_dir = os.path.dirname(config_file)
                # 层文件路径可能是 digest 的后缀部分
                layer_filename = digest.replace('sha256:', '') + '.tar.gz'
                layer_path = os.path.join(base_dir, layer_filename)
                if os.path.exists(layer_path):
                    layer_size = os.path.getsize(layer_path)

            layers.append({
                "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
                "size": layer_size,
                "digest": digest
            })

        manifest = {
            "schemaVersion": 2,
            "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
            "config": {
                "mediaType": "application/vnd.docker.container.image.v1+json",
                "size": config_size,
                "digest": config_digest
            },
            "layers": layers
        }

        return manifest

    def _push_manifest(self, repo: str, tag: str, manifest: Dict) -> bool:
        """推送 manifest"""
        manifest_url = f"{self.registry_url}/v2/{repo}/manifests/{tag}"

        try:
            resp = self.session.put(
                manifest_url,
                data=json.dumps(manifest),
                headers={
                    'Content-Type': 'application/vnd.docker.distribution.manifest.v2+json'
                },
                timeout=30
            )

            if resp.status_code in [201, 202, 204]:
                return True
            else:
                print(f"  Manifest push failed: {resp.status_code}")
                print(f"  Response: {resp.text[:500]}")
                return False

        except requests.RequestException as e:
            print(f"  Error pushing manifest: {e}")
            return False


def main():
    """主函数 - 推送 GAAS 镜像"""
    pusher = DockerRegistryPusher("https://registry.aizcspace.com")

    # 推送后端镜像
    print("\n" + "="*60)
    print("PUSHING BACKEND IMAGE")
    print("="*60)

    success = pusher.push_image(
        local_image="gaas-platform-backend",
        remote_repo="gaas/gateway",
        tag="latest"
    )

    if not success:
        print("\n❌ Failed to push backend image")
        sys.exit(1)

    print("\n✅ All images pushed successfully!")


if __name__ == "__main__":
    main()
