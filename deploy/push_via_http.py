#!/usr/bin/env python3
"""
通过 HTTP API 直接推送 Docker 镜像到 registry
"""
import json
import hashlib
import tarfile
import io
import requests
import sys
import os

REGISTRY = "https://registry.aizcspace.com"
REPO = "gaas/gateway"
TAG = "latest"

def push_image_via_http():
    """推送镜像到 HTTP registry"""

    # 步骤1: 获取源镜像的 manifest
    print("获取源镜像 manifest...")

    # 从本地 Docker 导出镜像
    print("导出镜像到 tar...")
    os.system(f"docker save 10.54.0.2:5000/gaas/gateway:latest -o /tmp/backend_src.tar")

    # 解压 tar 文件
    print("解压镜像层...")
    with tarfile.open("/tmp/backend_src.tar", "r") as tar:
        # 读取 manifest.json
        manifest_member = tar.getmember("manifest.json")
        manifest_file = tar.extractfile(manifest_member)
        manifest = json.loads(manifest_file.read())

        print(f"找到 {len(manifest)} 个镜像")

        for img in manifest:
            config_file = img["Config"]
            layers = img["Layers"]

            print(f"推送 {len(layers)} 个层...")

            # 上传每一层
            for layer in layers:
                layer_path = layer
                layer_member = tar.getmember(layer_path)
                layer_data = tar.extractfile(layer_member).read()

                # 计算 digest
                digest = "sha256:" + hashlib.sha256(layer_data).hexdigest()
                print(f"  推送层: {digest[:20]}... ({len(layer_data)} bytes)")

                # 检查层是否已存在
                check_url = f"{REGISTRY}/v2/{REPO}/blobs/{digest}"
                resp = requests.head(check_url, timeout=10)
                if resp.status_code == 200:
                    print(f"    层已存在，跳过")
                    continue

                # 开始上传
                init_url = f"{REGISTRY}/v2/{REPO}/blobs/uploads/"
                resp = requests.post(init_url, timeout=10)
                if resp.status_code != 202:
                    print(f"    初始化上传失败: {resp.status_code}")
                    continue

                upload_url = resp.headers.get("Location")
                if not upload_url:
                    print(f"    没有上传 URL")
                    continue

                # 上传数据
                if upload_url.startswith("/"):
                    upload_url = REGISTRY + upload_url

                resp = requests.put(
                    upload_url,
                    data=layer_data,
                    params={"digest": digest},
                    timeout=300
                )
                if resp.status_code not in [201, 202]:
                    print(f"    上传失败: {resp.status_code}")
                    continue
                print(f"    上传成功")

            # 上传 config
            config_member = tar.getmember(config_file)
            config_data = tar.extractfile(config_member).read()
            config_digest = "sha256:" + hashlib.sha256(config_data).hexdigest()

            print(f"推送 config: {config_digest[:20]}...")
            check_url = f"{REGISTRY}/v2/{REPO}/blobs/{config_digest}"
            resp = requests.head(check_url, timeout=10)
            if resp.status_code != 200:
                # 上传 config
                init_url = f"{REGISTRY}/v2/{REPO}/blobs/uploads/"
                resp = requests.post(init_url, timeout=10)
                if resp.status_code == 202:
                    upload_url = resp.headers.get("Location")
                    if upload_url:
                        if upload_url.startswith("/"):
                            upload_url = REGISTRY + upload_url
                        resp = requests.put(
                            upload_url,
                            data=config_data,
                            params={"digest": config_digest},
                            timeout=300
                        )
                        if resp.status_code in [201, 202]:
                            print(f"  config 上传成功")

            # 上传 manifest
            print("上传 manifest...")
            # 构造 manifest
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

            for layer in layers:
                layer_member = tar.getmember(layer)
                layer_data = tar.extractfile(layer_member).read()
                digest = "sha256:" + hashlib.sha256(layer_data).hexdigest()
                new_manifest["layers"].append({
                    "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
                    "size": len(layer_data),
                    "digest": digest
                })

            manifest_url = f"{REGISTRY}/v2/{REPO}/manifests/{TAG}"
            resp = requests.put(
                manifest_url,
                data=json.dumps(new_manifest).encode(),
                headers={"Content-Type": "application/vnd.docker.distribution.manifest.v2+json"},
                timeout=30
            )
            if resp.status_code in [201, 200]:
                print(f"推送成功: {REGISTRY}/{REPO}:{TAG}")
            else:
                print(f"manifest 上传失败: {resp.status_code}")
                print(resp.text)

    # 清理
    os.remove("/tmp/backend_src.tar")

if __name__ == "__main__":
    push_image_via_http()
