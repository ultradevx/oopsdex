#!/usr/bin/env bash
# Publishes the Docker image of a release for Intel and ARM, as this version and as "latest".
# Run scripts/build-release.sh before, and log in with "docker login ghcr.io".
# Usage: scripts/image.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/.."
image=ghcr.io/ultradevx/oopsdex

# The builder that Docker has by default can't make an image for two processors.
docker buildx create --name oopsdex --driver docker-container
trap 'docker buildx rm oopsdex' EXIT
# The first label shows the image on the page of the repo.
docker buildx build --builder oopsdex --push --platform linux/amd64,linux/arm64 \
  --tag "$image:${version#v}" --tag "$image:latest" \
  --label org.opencontainers.image.source=https://github.com/ultradevx/oopsdex \
  --label org.opencontainers.image.version="${version#v}" \
  --label org.opencontainers.image.revision="$(git rev-parse HEAD)" \
  --label org.opencontainers.image.licenses=MIT \
  --label org.opencontainers.image.description="Finds security problems in your code and signs of malware, and explains errors" .
