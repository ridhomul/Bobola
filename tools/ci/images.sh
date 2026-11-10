#!/usr/bin/env bash
set -euo pipefail

# Builds, scans, and optionally publishes the six application images.
# Required for publishing:
#   GHCR_USER, GHCR_TOKEN, COSIGN_PRIVATE_KEY_B64, COSIGN_PASSWORD
#
# Optional:
#   PUBLISH=1              push and sign (main branch only)
#   IMAGE_FILTER=player    build one image for local checks
#   GHCR_NAMESPACE         default: ridhomul/bobola
#   GIT_SHA                default: git rev-parse HEAD

registry="ghcr.io"
namespace="${GHCR_NAMESPACE:-ridhomul/bobola}"
sha="${GIT_SHA:-$(git rev-parse HEAD)}"
publish="${PUBLISH:-0}"
filter="${IMAGE_FILTER:-}"
workdir=".ci"
sbom_dir="$workdir/sbom"
cosign_image="${COSIGN_IMAGE:-ghcr.io/sigstore/cosign/cosign:v3.1.4}"

mkdir -p "$sbom_dir"
chmod 700 "$workdir"

cosign() {
  # The pinned Cosign image runs as a non-root user. Run it as the calling
  # user so it can write the key and SBOM paths under the 0700 work directory,
  # and point it at the Docker config written by `docker login`.
  docker run --rm \
    --user "$(id -u):$(id -g)" \
    -v "$PWD/$workdir:/work" \
    -v "$PWD/deploy/cosign-signing-config.json:/deploy/cosign-signing-config.json:ro" \
    -w /work \
    -e HOME=/tmp \
    -e DOCKER_CONFIG=/docker-config \
    -v "$HOME/.docker:/docker-config:ro" \
    -e COSIGN_PASSWORD \
    "$cosign_image" "$@"
}

images=(
  "player|services/player/Dockerfile|services/player"
  "performance|services/performance/Dockerfile|services/performance"
  "match|services/match/Dockerfile|services/match"
  "medical|services/medical/Dockerfile|services/medical"
  "contract|services/contract/Dockerfile|services/contract"
  "frontend|frontend/Dockerfile|."
)

if [ "$publish" = "1" ]; then
  for variable in GHCR_USER GHCR_TOKEN COSIGN_PRIVATE_KEY_B64 COSIGN_PASSWORD; do
    if [ -z "${!variable:-}" ]; then
      echo "error: $variable is required when PUBLISH=1" >&2
      exit 1
    fi
  done
fi

cleanup() {
  rm -f "$workdir/cosign.key" "$workdir/cosign.pub"
}
trap cleanup EXIT

if [ "$publish" = "1" ]; then
  printf '%s' "$GHCR_TOKEN" | docker login "$registry" -u "$GHCR_USER" --password-stdin
  printf '%s' "$COSIGN_PRIVATE_KEY_B64" | base64 -d > "$workdir/cosign.key"
  chmod 600 "$workdir/cosign.key"
  export COSIGN_PASSWORD
  cosign public-key --key /work/cosign.key > "$workdir/cosign.pub"

  if [ ! -f deploy/cosign.pub ]; then
    echo "error: deploy/cosign.pub is required when PUBLISH=1" >&2
    exit 1
  fi
  if ! diff -q "$workdir/cosign.pub" deploy/cosign.pub >/dev/null; then
    echo "error: deploy/cosign.pub does not match the configured signing key" >&2
    exit 1
  fi
fi

for entry in "${images[@]}"; do
  IFS='|' read -r name dockerfile context <<< "$entry"
  if [ -n "$filter" ] && [ "$filter" != "$name" ]; then
    continue
  fi

  image="$registry/$namespace/$name:$sha"
  sbom="$sbom_dir/$name.spdx.json"

  echo "==> build $image"
  docker build -f "$dockerfile" -t "$image" "$context"

  echo "==> trivy $image"
  docker run --rm \
    -v /var/run/docker.sock:/var/run/docker.sock \
    -v "$HOME/.cache/trivy:/root/.cache/trivy" \
    aquasec/trivy:0.76.2 image \
    --severity HIGH,CRITICAL \
    --ignore-unfixed \
    --scanners vuln \
    --exit-code 1 \
    --no-progress \
    "$image"

  echo "==> syft $image"
  docker run --rm \
    -v /var/run/docker.sock:/var/run/docker.sock \
    -v "$PWD/$sbom_dir:/out" \
    -e SYFT_CHECK_FOR_APP_UPDATE=false \
    anchore/syft:v1.57.1 "$image" -o "spdx-json=/out/$name.spdx.json"

  if [ "$publish" = "1" ]; then
    echo "==> push $image"
    docker push "$image"

    echo "==> attach SBOM $image"
    cosign attach sbom \
      --sbom "/work/sbom/$name.spdx.json" \
      --type spdx \
      "$image"

    echo "==> sign $image"
    # Cosign v3 rejects --tlog-upload=false when a signing config is active.
    # The committed config has empty Rekor and TSA sections, so signing does
    # not upload to a transparency log or timestamp authority.
    cosign sign \
      --yes \
      --key /work/cosign.key \
      --signing-config /deploy/cosign-signing-config.json \
      "$image"

    echo "==> verify $image"
    cosign verify \
      --key /work/cosign.pub \
      --insecure-ignore-tlog \
      "$image" >/dev/null
  fi
done

echo "image pipeline completed (publish=$publish, sha=$sha)"
