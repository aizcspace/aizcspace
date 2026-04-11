#!/usr/bin/env python3
"""
同步基础镜像到本地仓库
从 Docker Hub 拉取基础镜像，推送到 https://registry.aizcspace.com
"""

import subprocess
import sys
import argparse
from typing import List, Tuple

# 配置
REGISTRY = "https://registry.aizcspace.com"
NAMESPACE = "gaas"

# 基础镜像列表 - CI/CD 和部署所需
BASE_IMAGES = [
    # 后端构建
    ("golang:1.23-alpine", "golang:1.23-alpine"),
    ("golang:1.24-alpine", "golang:1.24-alpine"),

    # 前端构建
    ("node:22-alpine", "node:22-alpine"),
    ("node:20-alpine", "node:20-alpine"),

    # 运行时基础
    ("alpine:3.19", "alpine:3.19"),
    ("alpine:3.20", "alpine:3.20"),
    ("alpine:latest", "alpine:latest"),

    # Web 服务器
    ("nginx:alpine", "nginx:alpine"),
    ("nginx:latest", "nginx:latest"),

    # 数据库
    ("postgres:16-alpine", "postgres:16-alpine"),
    ("postgres:15-alpine", "postgres:15-alpine"),
    ("redis:7-alpine", "redis:7-alpine"),
    ("pgvector/pgvector:pg16", "pgvector:pg16"),

    # 消息队列
    ("nats:2-alpine", "nats:2-alpine"),
    ("nats:latest", "nats:latest"),

    # 工具镜像
    ("busybox:1.35", "busybox:1.35"),
    ("busybox:latest", "busybox:latest"),
    ("curlimages/curl:latest", "curl:latest"),

    # K8s 工具
    ("bitnami/kubectl:latest", "kubectl:latest"),
    ("alpine/helm:latest", "helm:latest"),

    # Docker 构建
    ("docker:24-dind", "docker:24-dind"),
    ("docker:25-dind", "docker:25-dind"),

    # 存储
    ("minio/minio:latest", "minio:latest"),

    # 证书管理
    ("cert-manager/cert-manager-controller:v1.13.0", "cert-manager-controller:v1.13.0"),
]

# CI/CD 专用镜像
CI_IMAGES = [
    # GitLab Runner
    ("gitlab/gitlab-runner:latest", "gitlab-runner:latest"),
    ("gitlab/gitlab-runner-helper:x86_64-latest", "gitlab-runner-helper:latest"),
]

# 安全扫描
SECURITY_IMAGES = [
    ("aquasec/trivy:latest", "trivy:latest"),
    ("anchore/syft:latest", "syft:latest"),
    ("anchore/grype:latest", "grype:latest"),
]


def run_command(cmd: List[str], description: str) -> bool:
    """运行命令并返回结果"""
    print(f"\n{'='*60}")
    print(f"{description}")
    print(f"命令: {' '.join(cmd)}")
    print('='*60)

    try:
        result = subprocess.run(
            cmd,
            capture_output=True,
            text=True,
            check=False
        )

        if result.returncode == 0:
            print(f"✓ 成功")
            if result.stdout:
                print(result.stdout[:500])  # 限制输出长度
            return True
        else:
            print(f"✗ 失败: {result.stderr}")
            return False
    except Exception as e:
        print(f"✗ 异常: {e}")
        return False


def pull_image(source: str) -> bool:
    """拉取镜像"""
    return run_command(
        ["docker", "pull", source],
        f"拉取镜像: {source}"
    )


def tag_image(source: str, target: str) -> bool:
    """标记镜像"""
    return run_command(
        ["docker", "tag", source, target],
        f"标记镜像: {source} -> {target}"
    )


def push_image(target: str) -> bool:
    """推送镜像到仓库"""
    return run_command(
        ["docker", "push", target],
        f"推送镜像: {target}"
    )


def sync_image(source: str, target_name: str, dry_run: bool = False) -> bool:
    """同步单个镜像"""
    target = f"{REGISTRY}/{NAMESPACE}/{target_name}"

    print(f"\n{'#'*60}")
    print(f"# 同步镜像: {source}")
    print(f"# 目标: {target}")
    print('#'*60)

    if dry_run:
        print("[DRY RUN] 跳过实际执行")
        return True

    # 1. 拉取源镜像
    if not pull_image(source):
        print(f"⚠️ 拉取失败，尝试继续...")
        # 如果本地已有镜像，继续尝试
        check_result = subprocess.run(
            ["docker", "images", source, "-q"],
            capture_output=True,
            text=True
        )
        if not check_result.stdout.strip():
            print(f"✗ 本地没有镜像 {source}，跳过")
            return False

    # 2. 标记镜像
    if not tag_image(source, target):
        print(f"✗ 标记失败")
        return False

    # 3. 推送镜像
    if not push_image(target):
        print(f"✗ 推送失败")
        return False

    print(f"✓ 镜像同步完成: {target}")
    return True


def main():
    parser = argparse.ArgumentParser(
        description="同步基础镜像到本地仓库"
    )
    parser.add_argument(
        "--category",
        choices=["all", "base", "ci", "security"],
        default="base",
        help="镜像类别 (默认: base)"
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="仅显示要执行的命令，不实际执行"
    )
    parser.add_argument(
        "--registry",
        default=REGISTRY,
        help=f"目标仓库地址 (默认: {REGISTRY})"
    )
    parser.add_argument(
        "--namespace",
        default=NAMESPACE,
        help=f"仓库命名空间 (默认: {NAMESPACE})"
    )

    args = parser.parse_args()

    # 选择镜像列表
    if args.category == "all":
        images = BASE_IMAGES + CI_IMAGES + SECURITY_IMAGES
    elif args.category == "base":
        images = BASE_IMAGES
    elif args.category == "ci":
        images = CI_IMAGES
    elif args.category == "security":
        images = SECURITY_IMAGES
    else:
        images = BASE_IMAGES

    print("="*60)
    print("GAAS Platform - 基础镜像同步工具")
    print("="*60)
    print(f"目标仓库: {args.registry}")
    print(f"命名空间: {args.namespace}")
    print(f"镜像类别: {args.category}")
    print(f"镜像数量: {len(images)}")
    print("="*60)

    if args.dry_run:
        print("\n[DRY RUN 模式] 仅显示命令，不实际执行\n")

    # 统计
    success = 0
    failed = 0

    # 同步每个镜像
    for source, target_name in images:
        if sync_image(source, target_name, args.dry_run):
            success += 1
        else:
            failed += 1

    # 总结
    print("\n" + "="*60)
    print("同步完成!")
    print("="*60)
    print(f"成功: {success}/{len(images)}")
    print(f"失败: {failed}/{len(images)}")

    if failed > 0:
        print("\n失败的镜像:")
        for source, target_name in images:
            target = f"{args.registry}/{args.namespace}/{target_name}"
            # 这里可以记录失败的镜像

    return 0 if failed == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
