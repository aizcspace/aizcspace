#!/usr/bin/env python3
"""
推送前端镜像到本地Registry
"""

import sys
sys.path.insert(0, '/home/anzhe/gaas-platform')

from scripts.push_image_v2 import DockerRegistryPusher

pusher = DockerRegistryPusher("https://registry.aizcspace.com")
success = pusher.push_image("gaas-frontend", "gaas/frontend", "latest")

sys.exit(0 if success else 1)
