#!/usr/bin/env bash
set -euo pipefail

# Verifies the Cosign signature on every published image for one release before
# the host pulls it. Run on the deployment host, or anywhere with access to the
# registry.
#
# Usage:
#   IMAGE_TAG=<commit-sha> tools/ci/verify-images.sh
#
# Required:
#   IMAGE_TAG          Full Git commit SHA of the release.
#
# Optional:
#   IMAGE_REPOSITORY   Default: ghcr.io/ridhomul/bobola
#   COSIGN_PUBLIC_KEY  Default: deploy/cosign.pub
#   COSIGN_IMAGE       Default: ghcr.io/sigstore/cosign/cosign:v3.1.4
#   DOCKER_CONFIG_DIR  Default: $HOME/.docker
#
# The script fails on the first image that does not verify. It never prints a
# credential and never modifies a registry.

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
repository="${IMAGE_REPOSITORY:-ghcr.io/ridhomul/bobola}"
public_key="${COSIGN_PUBLIC_KEY:-$repo_root/deploy/cosign.pub}"
cosign_image="${COSIGN_IMAGE:-ghcr.io/sigstore/cosign/cosign:v3.1.4}"
docker_config="${DOCKER_CONFIG_DIR:-$HOME/.docker}"

if [ -z "${IMAGE_TAG:-}" ]; then
  echo "error: IMAGE_TAG is required and must be the release commit SHA" >&2
  exit 1
fi

if [ ! -f "$public_key" ]; then
  echo "error: public key not found at $public_key" >&2
  exit 1
fi

case "$IMAGE_TAG" in
  *[!0-9a-f]* | "")
    echo "error: IMAGE_TAG must be a lowercase commit SHA" >&2
    exit 1
    ;;
esac

images=(player performance match medical contract frontend)

# The signing container runs as the calling user so it can read the key, and
# mounts only that key. The Docker configuration carries the registry
# credential the packages are private, so it is mounted read-only.
cosign() {
  docker run --rm \
    --user "$(id -u):$(id -g)" \
    -e HOME=/tmp \
    -e DOCKER_CONFIG=/docker-config \
    -v "$public_key:/work/cosign.pub:ro" \
    -v "$docker_config:/docker-config:ro" \
    -w /work \
    "$cosign_image" "$@"
}

for name in "${images[@]}"; do
  image="$repository/$name:$IMAGE_TAG"

  # Resolve the tag to its digest so the signature is checked against the exact
  # content that will be pulled, not against a mutable name.
  digest="$(docker buildx imagetools inspect "$image" --format '{{.Manifest.Digest}}' 2>/dev/null || true)"
  if [ -z "$digest" ]; then
    echo "error: cannot resolve $image" >&2
    exit 1
  fi

  printf 'verifying %s@%s ... ' "$name" "${digest#sha256:}"
  if cosign verify \
    --key /work/cosign.pub \
    --insecure-ignore-tlog \
    "$repository/$name@$digest" >/dev/null 2>&1; then
    echo "ok"
  else
    echo "FAILED" >&2
    echo "error: signature verification failed for $image" >&2
    exit 1
  fi
done

echo "all ${#images[@]} images verified for $IMAGE_TAG"
