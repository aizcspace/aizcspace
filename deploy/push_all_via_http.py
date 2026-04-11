#!/usr/bin/env python3
"""
通过 HTTP API 推送所有 Docker 镜像到 registry
"""
import json
import hashlib
import tarfile
import requests
import os
import subprocess

REGISTRY = "https://registry.aizcspace.com"

# 定义要推送的镜像
IMAGES = [
    ("gaas-registry/platform/backend:v1.0.0", "gaas/backend", "v1.0.0"),
    ("gaas-registry/platform/backend:v1.0.0", "gaas/gateway", "v1.0.0"),
    ("gaas-registry/platform/backend:v1.0.0", "gaas/user-svc", "v1.0.0"),
    ("gaas-registry/platform/backend:v1.0.0", "gaas/token-svc", "v1.0.0"),
    ("gaas-registry/platform/backend:v1.0.0", "gaas/miner-svc", "v1.0.0"),
    ("gaas-registry/platform/backend:v1.0.0", "gaas/marketplace-svc", "v1.0.0"),
    ("gaas-registry/platform/backend:v1.0.0", "gaas/workflow-svc", "v1.0.0"),
    ("gaas-registry/platform/frontend:v1.0.0", "gaas/frontend", "v1.0.0"),
]

def push_image(src_image, repo, tag):
    """推送单个镜像"""
    print(f"\n{'='*60}")
    print(f"推送: {src_image} -> {REGISTRY}/{repo}:{tag}")
    print('='*60)

    tar_file = f"/tmp/{repo.replace('/', '_')}_{tag}.tar"

    # 导出镜像
    print(f"导出镜像...")
    result = subprocess.run(
        ["docker", "save", src_image, "-o", tar_file],
        capture_output=True
    )
    if result.returncode != 0:
        print(f"导出失败: {result.stderr.decode()}")
        return False

    try:
        with tarfile.open(tar_file, "r") as tar:
            manifest_member = tar.getmember("manifest.json")
            manifest_file = tar.extractfile(manifest_member)
            manifest = json.loads(manifest_file.read())

            for img in manifest:
                config_file = img["Config"]
                layers = img["Layers"]

                print(f"推送 {len(layers)} 个层...")

                # 上传每一层
                for layer in layers:
                    layer_member = tar.getmember(layer)
                    layer_data = tar.extractfile(layer_member).read()
                    digest = "sha256:" + hashlib.sha256(layer_data).hexdigest()

                    # 检查层是否已存在
                    check_url = f"{REGISTRY}/v2/{repo}/blobs/{digest}"
                    resp = requests.head(check_url, timeout=10)
                    if resp.status_code == 200:
                        print(f"  {digest[:16]}... 已存在")
                        continue

                    # 开始上传
                    init_url = f"{REGISTRY}/v2/{repo}/blobs/uploads/"
                    resp = requests.post(init_url, timeout=10)
                    if resp.status_code != 202:
                        print(f"  初始化失败: {resp.status_code}")
                        continue

                    upload_url = resp.headers.get("Location")
                    if not upload_url:
                        continue

                    if upload_url.startswith("/"):
                        upload_url = REGISTRY + upload_url

                    resp = requests.put(
                        upload_url,
                        data=layer_data,
                        params={"digest": digest},
                        timeout=300
                    )
                    if resp.status_code in [201, 202]:
                        print(f"  {digest[:16]}... 上传成功")
                    else:
                        print(f"  {digest[:16]}... 上传失败: {resp.status_code}")

                # 上传 config
                config_member = tar.getmember(config_file)
                config_data = tar.extractfile(config_member).read()
                config_digest = "sha256:" + hashlib.sha256(config_data).hexdigest()

                check_url = f"{REGISTRY}/v2/{repo}/blobs/{config_digest}"
                resp = requests.head(check_url, timeout=10)
                if resp.status_code != 200:
                    init_url = f"{REGISTRY}/v2/{repo}/blobs/uploads/"
                    resp = requests.post(init_url, timeout=10)
                    if resp.status_code == 202:
                        upload_url = resp.headers.get("Location")
                        if upload_url:
                            if upload_url.startswith("/"):
                                upload_url = REGISTRY + upload_url
                            requests.put(
                                upload_url,
                                data=config_data,
                                params={"digest": config_digest},
                                timeout=300
                            )

                # 上传 manifest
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

                manifest_url = f"{REGISTRY}/v2/{repo}/manifests/{tag}"
                resp = requests.put(
                    manifest_url,
                    data=json.dumps(new_manifest).encode(),
                    headers={"Content-Type": "application/vnd.docker.distribution.manifest.v2+json"},
                    timeout=30
                )
                if resp.status_code in [201, 200]:
                    print(f"✓ 推送成功: {REGISTRY}/{repo}:{tag}")
                    return True
                else:
                    print(f"✗ manifest 失败: {resp.status_code}")
                    return False

    finally:
        if os.path.exists(tar_file):
            os.remove(tar_file)

    return True

def main():
    print("="*60)
    print("GAAS Platform 镜像推送")
    print(f"Registry: {REGISTRY}")
    print("="*60)

    success_count = 0
    for src_image, repo, tag in IMAGES:
        if push_image(src_image, repo, tag):
            success_count += 1
            # 同时推送 latest 标签
            if tag == "v1.0.0":
                push_image(src_image, repo, "latest")

    print(f"\n{'='*60}")
    print(f"完成: {success_count}/{len(IMAGES)} 个镜像推送成功")
    print('='*60)

if __name__ == "__main__":
    main()
