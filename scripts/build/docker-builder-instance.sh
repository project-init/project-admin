#!/usr/bin/env sh
set -e

# BuildKit and Docker Hub images come through Google's mirror (see docker/buildkitd.toml). An existing
# te-docker-builder keeps its old settings until you run `docker buildx rm te-docker-builder`.
if ! docker buildx ls | grep -q ^te-docker-builder; then
  docker buildx create --name te-docker-builder --driver=docker-container --driver-opt default-load=true \
    --driver-opt image=mirror.gcr.io/moby/buildkit:buildx-stable-1 --buildkitd-config docker/buildkitd.toml --use --bootstrap;
fi
