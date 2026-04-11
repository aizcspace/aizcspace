#!/usr/bin/env python3
"""
推送 Docker 镜像到本地仓库 - 使用 buildx 直接推送到 HTTP registry
"""
import subprocess
import sys
import json
import os

def run_cmd(cmd, check=True, env=None):
    """运行命令并返回输出"""
    print(f"执行: {cmd}")
    # 设置环境变量强制使用 HTTP
    new_env = os.environ.copy()
    new_env['DOCKER_BUILDKIT'] = '0'
    if env:
        new_env.update(env)

    result = subprocess.run(cmd, shell=True, capture_output=True, text=True, env=new_env)
    if result.stdout:
        print(result.stdout)
    if result.stderr:
        print(result.stderr, file=sys.stderr)
    if check and result.returncode != 0:
        print(f"命令失败: {cmd}", file=sys.stderr)
    return result

def main():
    registry = "10.54.0.2:5000"
    image_name = "gaas/frontend"
    tag = "latest"

    full_image = f"{registry}/{image_name}:{tag}"
    source_image = "harbor.aizcspace.com/aizc/frontend:latest"

    # 检查源镜像是否存在
    result = run_cmd(f"docker images {source_image} --format json", check=False)
    if not result.stdout.strip():
        print(f"源镜像 {source_image} 不存在")
        sys.exit(1)

    # 给镜像打标签
    print(f"\n给镜像打标签: {source_image} -> {full_image}")
    run_cmd(f"docker tag {source_image} {full_image}")

    # 方法1: 尝试使用 docker push
    print(f"\n方法1: 推送镜像到 {registry}...")
    result = run_cmd(f"docker push {full_image}", check=False)

    if result.returncode == 0:
        print(f"\n✅ 镜像推送成功: {full_image}")
    else:
        print(f"\n方法1失败，尝试方法2...")

        # 方法2: 导出镜像并使用 skopeo 或 curl 上传
        print("\n方法2: 导出镜像并手动上传...")

        # 创建临时目录
        import tempfile
        with tempfile.TemporaryDirectory() as tmpdir:
            tar_file = os.path.join(tmpdir, "frontend.tar")

            # 导出镜像
            print(f"导出镜像到 {tar_file}...")
            run_cmd(f"docker save {full_image} -o {tar_file}")

            # 检查文件大小
            size = os.path.getsize(tar_file)
            print(f"镜像文件大小: {size / 1024 / 1024:.2f} MB")

            # 尝试使用 crane 或 skopeo
            result = run_cmd("which skopeo", check=False)
            if result.returncode == 0:
                print("使用 skopeo 推送...")
                run_cmd(f"skopeo copy --dest-tls-verify=false docker-archive:{tar_file} docker://{full_image}")
            else:
                print("skopeo 未安装，尝试使用 crane...")
                result = run_cmd("which crane", check=False)
                if result.returncode == 0:
                    run_cmd(f"crane push --insecure {tar_file} {full_image}")
                else:
                    print("❌ 没有可用的推送工具 (skopeo/crane)")
                    print("请手动安装 skopeo: apt-get install -y skopeo")
                    sys.exit(1)

    # 验证推送
    print("\n验证镜像...")
    verify = run_cmd(f"curl -s http://{registry}/v2/{image_name}/tags/list", check=False)
    if verify.returncode == 0:
        print(f"仓库中的标签: {verify.stdout}")

if __name__ == "__main__":
    main()
