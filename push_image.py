#!/usr/bin/env python3
"""
Push Docker image to private registry using HTTP API
"""

import os
import sys
import json
import tarfile
import hashlib
import requests
import tempfile
import subprocess
from pathlib import Path

REGISTRY = "https://registry.aizcspace.com"
PROXY = {}

def get_image_manifest(image_name):
    """Get image manifest from local Docker"""
    result = subprocess.run(
        ["docker", "inspect", image_name],
        capture_output=True,
        text=True
    )
    if result.returncode != 0:
        print(f"Error inspecting image: {result.stderr}")
        return None
    return json.loads(result.stdout)[0]

def calculate_digest(content):
    """Calculate SHA256 digest"""
    return hashlib.sha256(content).hexdigest()

def upload_blob(repository, digest, content, size):
    """Upload a blob to registry"""
    # Start upload
    resp = requests.post(
        f"http://{REGISTRY}/v2/{repository}/blobs/uploads/",
        proxies=PROXY
    )
    if resp.status_code not in [202, 201]:
        print(f"Failed to start upload: {resp.status_code}")
        return False

    upload_url = resp.headers.get("Location", "")
    if not upload_url.startswith("http"):
        upload_url = f"http://{REGISTRY}{upload_url}"

    # Complete upload
    resp = requests.put(
        upload_url,
        params={"digest": f"sha256:{digest}"},
        data=content,
        headers={"Content-Length": str(size)},
        proxies=PROXY
    )
    if resp.status_code not in [201, 202, 204]:
        print(f"Failed to upload blob: {resp.status_code}")
        return False

    return True

def upload_manifest(repository, manifest, tag):
    """Upload manifest to registry"""
    manifest_json = json.dumps(manifest).encode()
    resp = requests.put(
        f"http://{REGISTRY}/v2/{repository}/manifests/{tag}",
        data=manifest_json,
        headers={"Content-Type": "application/vnd.docker.distribution.manifest.v2+json"},
        proxies=PROXY
    )
    if resp.status_code not in [201, 202, 204]:
        print(f"Failed to upload manifest: {resp.status_code}")
        return False
    return True

def push_image(image_name, tag="latest"):
    """Push image to registry"""
    # Parse image name
    if ":" in image_name:
        image_name, tag = image_name.rsplit(":", 1)

    repository = image_name.replace(f"{REGISTRY}/", "")
    print(f"Pushing {repository}:{tag} to {REGISTRY}...")

    # Export image to tar
    with tempfile.NamedTemporaryFile(suffix=".tar", delete=False) as tmp:
        tmp_path = tmp.name

    result = subprocess.run(
        ["docker", "save", f"{image_name}:{tag}"],
        stdout=open(tmp_path, "wb")
    )
    if result.returncode != 0:
        print("Failed to export image")
        return False

    # Extract and upload layers
    with tarfile.open(tmp_path, "r") as tar:
        members = tar.getmembers()
        manifest_member = None
        for member in members:
            if member.name == "manifest.json":
                manifest_member = member
                break

        if not manifest_member:
            print("No manifest found")
            return False

        manifest_data = json.loads(tar.extractfile(manifest_member).read())[0]

        # Upload each layer
        for layer_file in manifest_data.get("Layers", []):
            print(f"  Uploading layer: {layer_file}")
            layer_data = tar.extractfile(layer_file).read()
            digest = calculate_digest(layer_data)
            size = len(layer_data)

            # Check if blob exists
            resp = requests.head(
                f"http://{REGISTRY}/v2/{repository}/blobs/sha256:{digest}",
                proxies=PROXY
            )
            if resp.status_code == 200:
                print(f"    Layer exists (sha256:{digest[:12]}...)")
            else:
                if not upload_blob(repository, digest, layer_data, size):
                    print(f"    Failed to upload layer")
                    return False
                print(f"    Uploaded (sha256:{digest[:12]}...)")

        # Upload config
        config_file = manifest_data.get("Config")
        if config_file:
            print(f"  Uploading config...")
            config_data = tar.extractfile(config_file).read()
            digest = calculate_digest(config_data)
            size = len(config_data)

            resp = requests.head(
                f"http://{REGISTRY}/v2/{repository}/blobs/sha256:{digest}",
                proxies=PROXY
            )
            if resp.status_code != 200:
                upload_blob(repository, digest, config_data, size)

            # Create and upload manifest
            new_manifest = {
                "schemaVersion": 2,
                "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
                "config": {
                    "mediaType": "application/vnd.docker.container.image.v1+json",
                    "size": size,
                    "digest": f"sha256:{digest}"
                },
                "layers": []
            }

            for layer_file in manifest_data.get("Layers", []):
                layer_data = tar.extractfile(layer_file).read()
                layer_digest = calculate_digest(layer_data)
                layer_size = len(layer_data)
                new_manifest["layers"].append({
                    "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
                    "size": layer_size,
                    "digest": f"sha256:{layer_digest}"
                })

            print(f"  Uploading manifest...")
            if upload_manifest(repository, new_manifest, tag):
                print(f"Successfully pushed {repository}:{tag}")
                return True

    # Cleanup
    os.unlink(tmp_path)
    return False

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print(f"Usage: {sys.argv[0]} <image_name>[:tag]")
        sys.exit(1)

    image = sys.argv[1]
    if push_image(image):
        print("Done!")
        sys.exit(0)
    else:
        print("Failed!")
        sys.exit(1)
