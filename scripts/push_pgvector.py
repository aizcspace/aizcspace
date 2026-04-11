#!/usr/bin/env python3
"""
推送pgvector镜像到本地Registry
"""

import sys
sys.path.insert(0, '/home/anzhe/gaas-platform')

from scripts.push_image import DockerRegistryPusher

pusher = DockerRegistryPusher("https://registry.aizcspace.com")

success = pusher.push_image(
    local_image="ankane/pgvector",
    remote_repo="ankane/pgvector",
    tag="latest"
)

if not success:
    print("\n❌ Failed to push pgvector image")
    sys.exit(1)

print("\n✅ pgvector image pushed successfully!")
