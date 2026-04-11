#!/usr/bin/env python3
"""
推送镜像到本地Registry - 修复版
"""

import os
import sys
import json
import tarfile
import hashlib
import requests
from pathlib import Path
from typing import Dict, List, Optional

class DockerRegistryPusher:
    def __init__(self, registry_url: str = "https://registry.aizcspace.com"):
        self.registry_url = registry_url.rstrip('/')
        self.session = requests.Session()
        self.session.headers.update({
            'Accept': 'application/vnd.docker.distribution.manifest.v2+json'
        })

    def _calculate_digest(self, file_path: str) -> str:
        """计算文件sha256 digest"""
        sha256_hash = hashlib.sha256()
        with open(file_path, 'rb') as f:
            for chunk in iter(lambda: f.read(8192), b''):
                sha256_hash.update(chunk)
        return f"sha256:{sha256_hash.hexdigest()}"

    def _get_file_size(self, file_path: str) -> int:
        """获取文件大小"""
        return os.path.getsize(file_path)

    def _check_blob_exists(self, repo: str, digest: str) -> bool:
        """检查blob是否已存在"""
        check_url = f"{self.registry_url}/v2/{repo}/blobs/{digest}"
        try:
            resp = self.session.head(check_url, timeout=10)
            return resp.status_code == 200
        except:
            return False

    def _upload_blob(self, repo: str, blob_path: str, digest: str) -> bool:
        """上传blob"""
        file_size = self._get_file_size(blob_path)
        print(f"  Uploading {file_size} bytes...")

        # 1. 获取上传URL
        upload_url = f"{self.registry_url}/v2/{repo}/blobs/uploads/"
        resp = self.session.post(upload_url, timeout=10)
        if resp.status_code not in [202, 201]:
            print(f"  Failed to initiate upload: {resp.status_code}")
            return False

        upload_location = resp.headers.get('Location')
        if not upload_location:
            print("  No upload location in response")
            return False

        if not upload_location.startswith('http'):
            upload_location = self.registry_url + upload_location

        # 添加digest参数
        separator = '&' if '?' in upload_location else '?'
        upload_location = f"{upload_location}{separator}digest={digest}"

        # 2. 上传数据
        with open(blob_path, 'rb') as f:
            resp = self.session.put(
                upload_location,
                data=f,
                headers={'Content-Type': 'application/octet-stream'},
                timeout=300
            )

        if resp.status_code not in [201, 202, 204]:
            print(f"  Failed to upload blob: {resp.status_code}")
            return False

        print(f"  Uploaded {digest[:19]}...")
        return True

    def push_image(self, local_image: str, remote_repo: str, tag: str = "latest") -> bool:
        """推送镜像到Registry"""
        print(f"\n{'='*60}")
        print(f"Pushing {local_image}:{tag} -> {self.registry_url}/{remote_repo}:{tag}")
        print(f"{'='*60}\n")

        # 保存镜像
        temp_tar = f"/tmp/docker_push_{local_image.replace('/', '_')}_{tag}.tar"
        print(f"Saving image to {temp_tar}...")

        import subprocess
        result = subprocess.run(
            ['docker', 'save', '-o', temp_tar, f'{local_image}:{tag}'],
            capture_output=True,
            text=True
        )
        if result.returncode != 0:
            print(f"Error saving image: {result.stderr}")
            return False

        try:
            # 解压tar
            extract_dir = f"/tmp/docker_push_{local_image.replace('/', '_')}_{tag}"
            os.makedirs(extract_dir, exist_ok=True)

            with tarfile.open(temp_tar, 'r') as tar:
                tar.extractall(extract_dir)

            # 读取manifest
            manifest_path = os.path.join(extract_dir, 'manifest.json')
            with open(manifest_path, 'r') as f:
                manifests = json.load(f)

            manifest = manifests[0]
            config_file = manifest['Config']
            layers = manifest['Layers']

            print(f"Found {len(layers)} layers")

            # 推送配置
            config_path = os.path.join(extract_dir, config_file)
            config_digest = self._calculate_digest(config_path)
            config_size = self._get_file_size(config_path)

            if not self._check_blob_exists(remote_repo, config_digest):
                print(f"\nPushing config...")
                if not self._upload_blob(remote_repo, config_path, config_digest):
                    return False
            else:
                print(f"  Config {config_digest[:19]}... already exists")

            # 推送层
            layer_digests = []
            for i, layer in enumerate(layers):
                layer_path = os.path.join(extract_dir, layer)
                layer_digest = self._calculate_digest(layer_path)
                layer_size = self._get_file_size(layer_path)

                print(f"\nPushing layer {i+1}/{len(layers)}...")
                if not self._check_blob_exists(remote_repo, layer_digest):
                    if not self._upload_blob(remote_repo, layer_path, layer_digest):
                        return False
                else:
                    print(f"  Layer {layer_digest[:19]}... already exists")

                layer_digests.append({
                    "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
                    "size": layer_size,
                    "digest": layer_digest
                })

            # 创建manifest
            manifest_obj = {
                "schemaVersion": 2,
                "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
                "config": {
                    "mediaType": "application/vnd.docker.container.image.v1+json",
                    "size": config_size,
                    "digest": config_digest
                },
                "layers": layer_digests
            }

            # 推送manifest
            print(f"\nPushing manifest...")
            manifest_url = f"{self.registry_url}/v2/{remote_repo}/manifests/{tag}"
            resp = self.session.put(
                manifest_url,
                data=json.dumps(manifest_obj),
                headers={'Content-Type': 'application/vnd.docker.distribution.manifest.v2+json'},
                timeout=30
            )

            if resp.status_code not in [201, 202, 204]:
                print(f"  Failed: {resp.status_code}")
                return False

            print(f"\n✅ Successfully pushed!")
            return True

        finally:
            import shutil
            if os.path.exists(temp_tar):
                os.remove(temp_tar)
            if os.path.exists(extract_dir):
                shutil.rmtree(extract_dir, ignore_errors=True)


if __name__ == "__main__":
    pusher = DockerRegistryPusher("https://registry.aizcspace.com")
    success = pusher.push_image("gaas-platform-backend", "gaas/gateway", "latest")
    sys.exit(0 if success else 1)
