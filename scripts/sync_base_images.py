#!/usr/bin/env python3
"""
拉取 Docker Hub 镜像并推送到本地私有 Registry (10.54.0.2:5000)
用于解决 CI 环境中无法直接访问 Docker Hub 的问题
"""
import json
import hashlib
import tarfile
import requests
import os
import subprocess
import sys

REGISTRY = "https://registry.aizcspace.com"

# 需要推送到本地 registry 的基础镜像
IMAGES = [
    # (Docker Hub 镜像, 本地 registry 仓库名, 标签)
    ("golang:1.23-alpine", "library/golang", "1.23-alpine"),
    ("node:20-alpine", "library/node", "20-alpine"),
    ("docker:24", "library/docker", "24"),
    ("docker:24-dind", "library/docker", "24-dind"),
    ("alpine:latest", "library/alpine", "latest"),
    ("nginx:alpine", "library/nginx", "alpine"),
    ("bitnami/kubectl:latest", "bitnami/kubectl", "latest"),
    ("alpine/helm:latest", "alpine/helm", "latest"),
]

def pull_image(image_name):
    """从 Docker Hub 拉取镜像"""
    print(f"\n📥 拉取镜像: {image_name}")
    result = subprocess.run(
        ["docker", "pull", image_name],
        capture_output=True,
        text=True
    )
    if result.returncode != 0:
        print(f"❌ 拉取失败: {result.stderr}")
        return False
    print(f"✅ 拉取成功")
    return True

def push_image_to_registry(src_image, repo, tag):
    """推送镜像到本地 registry"""
    print(f"\n{'='*60}")
    print(f"推送: {src_image} -> {REGISTRY}/{repo}:{tag}")
    print('='*60)

    tar_file = f"/tmp/docker_push_{repo.replace('/', '_')}_{tag}.tar"

    # 导出镜像
    print(f"📦 导出镜像...")
    result = subprocess.run(
        ["docker", "save", src_image, "-o", tar_file],
        capture_output=True
    )
    if result.returncode != 0:
        print(f"❌ 导出失败: {result.stderr.decode()}")
        return False

    try:
        with tarfile.open(tar_file, "r") as tar:
            manifest_member = tar.getmember("manifest.json")
            manifest_file = tar.extractfile(manifest_member)
            manifest = json.loads(manifest_file.read())

            for img in manifest:
                config_file = img["Config"]
                layers = img["Layers"]

                print(f"📤 推送 {len(layers)} 个层...")

                # 上传每一层
                for layer in layers:
                    layer_member = tar.getmember(layer)
                    layer_data = tar.extractfile(layer_member).read()
                    digest = "sha256:" + hashlib.sha256(layer_data).hexdigest()

                    # 检查层是否已存在
                    check_url = f"{REGISTRY}/v2/{repo}/blobs/{digest}"
                    resp = requests.head(check_url, timeout=10)
                    if resp.status_code == 200:
                        print(f"  ⏭️  {digest[:16]}... 已存在")
                        continue

                    # 开始上传
                    init_url = f"{REGISTRY}/v2/{repo}/blobs/uploads/"
                    resp = requests.post(init_url, timeout=10)
                    if resp.status_code != 202:
                        print(f"  ❌ 初始化失败: {resp.status_code}")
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
                        print(f"  ✅ {digest[:16]}... 上传成功")
                    else:
                        print(f"  ❌ {digest[:16]}... 上传失败: {resp.status_code}")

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
                    print(f"✅ 推送成功: {REGISTRY}/{repo}:{tag}")
                    return True
                else:
                    print(f"❌ manifest 失败: {resp.status_code}")
                    return False

    finally:
        if os.path.exists(tar_file):
            os.remove(tar_file)

    return True

def main():
    print("="*60)
    print("GAAS Platform - 基础镜像同步工具")
    print(f"Registry: {REGISTRY}")
    print("="*60)

    success_count = 0
    for src_image, repo, tag in IMAGES:
        # 先拉取镜像
        if not pull_image(src_image):
            print(f"⚠️ 跳过 {src_image} (拉取失败)")
            continue

        # 推送到本地 registry
        if push_image_to_registry(src_image, repo, tag):
            success_count += 1

    print(f"\n{'='*60}")
    print(f"完成: {success_count}/{len(IMAGES)} 个镜像推送成功")
    print('='*60)

    if success_count == len(IMAGES):
        print("\n✅ 所有镜像已同步到本地 registry")
        print("\n可以在 GitLab CI 中使用以下镜像:")
        for _, repo, tag in IMAGES:
            print(f"  - {REGISTRY}/{repo}:{tag}")
    else:
        print("\n⚠️ 部分镜像同步失败，请检查错误信息")
        sys.exit(1)

if __name__ == "__main__":
    main()
