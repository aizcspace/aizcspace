#!/usr/bin/env python3
"""
使用 registry HTTP API 直接推送镜像
"""
import hashlib
import json
import os
import tarfile
import requests
from pathlib import Path

def push_image_to_registry(tar_path, registry, repository, tag="latest"):
    """
    将 Docker tar 镜像推送到 registry
    """
    base_url = f"http://{registry}"
    repo_path = f"v2/{repository}"

    print(f"推送镜像到 {registry}/{repository}:{tag}")
    print(f"Tar 文件: {tar_path}")

    # 解压 tar 文件
    manifest = None
    with tarfile.open(tar_path, 'r') as tar:
        # 读取 manifest.json
        manifest_member = tar.getmember('manifest.json')
        manifest_file = tar.extractfile(manifest_member)
        manifest = json.loads(manifest_file.read())[0]

        print(f"\nManifest: {json.dumps(manifest, indent=2)}")

        # 推送每个 layer
        for layer in manifest.get('Layers', []):
            layer_path = f"{repo_path}/blobs/uploads/"
            print(f"\n推送 layer: {layer}")

            # 获取 layer 内容
            layer_member = tar.getmember(layer)
            layer_file = tar.extractfile(layer_member)
            layer_data = layer_file.read()

            # 计算 digest
            digest = f"sha256:{hashlib.sha256(layer_data).hexdigest()}"
            print(f"  Digest: {digest}")
            print(f"  Size: {len(layer_data)} bytes")

            # 检查 layer 是否已存在
            check_resp = requests.head(f"{base_url}/{repo_path}/blobs/{digest}")
            if check_resp.status_code == 200:
                print(f"  Layer 已存在，跳过")
                continue

            # 上传 layer
            # 1. 获取上传 URL
            resp = requests.post(f"{base_url}/{layer_path}")
            if resp.status_code != 202:
                print(f"  获取上传 URL 失败: {resp.status_code}")
                continue

            upload_url = resp.headers.get('Location')
            print(f"  上传 URL: {upload_url}")

            # 2. 上传数据
            if upload_url.startswith('/'):
                upload_url = f"{base_url}{upload_url}"

            resp = requests.put(
                upload_url,
                params={'digest': digest},
                data=layer_data,
                headers={'Content-Type': 'application/octet-stream'}
            )

            if resp.status_code in [201, 202]:
                print(f"  Layer 上传成功")
            else:
                print(f"  Layer 上传失败: {resp.status_code} - {resp.text}")

        # 推送 config
        config_file = manifest.get('Config')
        if config_file:
            print(f"\n推送 config: {config_file}")
            config_member = tar.getmember(config_file)
            config_data = tar.extractfile(config_member).read()

            config_digest = f"sha256:{hashlib.sha256(config_data).hexdigest()}"
            print(f"  Digest: {config_digest}")

            # 检查是否已存在
            check_resp = requests.head(f"{base_url}/{repo_path}/blobs/{config_digest}")
            if check_resp.status_code != 200:
                resp = requests.post(f"{base_url}/{layer_path}")
                upload_url = resp.headers.get('Location')
                if upload_url.startswith('/'):
                    upload_url = f"{base_url}{upload_url}"

                resp = requests.put(
                    upload_url,
                    params={'digest': config_digest},
                    data=config_data,
                    headers={'Content-Type': 'application/octet-stream'}
                )

                if resp.status_code in [201, 202]:
                    print(f"  Config 上传成功")
                else:
                    print(f"  Config 上传失败: {resp.status_code}")
            else:
                print(f"  Config 已存在")

        # 构建新的 manifest
        new_manifest = {
            "schemaVersion": 2,
            "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
            "config": {
                "mediaType": "application/vnd.docker.container.image.v1+json",
                "size": len(config_data),
                "digest": config_digest
            },
            "layers": []
        }

        for layer in manifest.get('Layers', []):
            layer_member = tar.getmember(layer)
            layer_data = tar.extractfile(layer_member).read()
            layer_digest = f"sha256:{hashlib.sha256(layer_data).hexdigest()}"

            new_manifest['layers'].append({
                "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
                "size": len(layer_data),
                "digest": layer_digest
            })

        # 推送 manifest
        print(f"\n推送 manifest...")
        manifest_json = json.dumps(new_manifest)
        resp = requests.put(
            f"{base_url}/{repo_path}/manifests/{tag}",
            data=manifest_json,
            headers={'Content-Type': 'application/vnd.docker.distribution.manifest.v2+json'}
        )

        if resp.status_code == 201:
            print(f"✅ Manifest 推送成功!")
        else:
            print(f"❌ Manifest 推送失败: {resp.status_code} - {resp.text}")
            return False

    return True

def main():
    tar_path = "/tmp/frontend.tar"
    registry = "10.54.0.2:5000"
    repository = "gaas/frontend"
    tag = "latest"

    if not os.path.exists(tar_path):
        print(f"错误: {tar_path} 不存在")
        return

    success = push_image_to_registry(tar_path, registry, repository, tag)

    if success:
        print(f"\n✅ 镜像推送成功: {registry}/{repository}:{tag}")

        # 验证
        resp = requests.get(f"http://{registry}/v2/{repository}/tags/list")
        if resp.status_code == 200:
            print(f"仓库中的标签: {resp.json()}")
    else:
        print(f"\n❌ 镜像推送失败")

if __name__ == "__main__":
    main()
