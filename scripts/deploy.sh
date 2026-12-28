#!/usr/bin/env bash
set -euo pipefail

# Build & push Docker images (api + web) to GHCR, and optionally deploy to a remote server via SSH.
#
# Usage:
#   scripts/deploy.sh [options]
#
# Examples:
#   # Build and push to GHCR only (no server needed)
#   scripts/deploy.sh --also-latest
#
#   # Build, push to GHCR with current git SHA, and deploy via SSH
#   scripts/deploy.sh --host ubuntu@203.0.113.10 --also-latest
#
#   # Deploy an already-published tag (e.g. from .github/workflows/ghcr.yml) without rebuilding
#   scripts/deploy.sh --host ubuntu@203.0.113.10 --tag v0.1.0 --skip-build
#
#   # Preview commands without pushing or connecting
#   scripts/deploy.sh --dry-run
#
# Prerequisites:
#   - Local: docker (with buildx), logged in to ghcr.io (`docker login ghcr.io`)
#   - Remote: docker + docker compose plugin, and <DEPLOY_DIR>/.env populated with secrets
#             (see .env.example). If the GHCR packages are private, pass GHCR_TOKEN and
#             GHCR_USER in the local environment or pre-login on the remote host.

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT_DIR"

# Defaults (can be overridden by env vars or CLI flags)
DEPLOY_HOST=${DEPLOY_HOST:-}
DEPLOY_DIR=${DEPLOY_DIR:-/opt/tunaique-cloud}
DEPLOY_PORT=${DEPLOY_PORT:-22}
DEPLOY_KEY=${DEPLOY_KEY:-}
GHCR_OWNER=${GHCR_OWNER:-}
GHCR_USER=${GHCR_USER:-}
IMAGE_TAG=${IMAGE_TAG:-}
PLATFORM=${PLATFORM:-linux/amd64}
VITE_GA_MEASUREMENT_ID=${VITE_GA_MEASUREMENT_ID:-}
SKIP_BUILD=false
ALSO_LATEST=false
DRY_RUN=false

usage() {
  cat >&2 <<'EOF'
usage: scripts/deploy.sh [options]

Options:
  -H, --host <user@host>     SSH target (env: DEPLOY_HOST). If omitted, only pushes images to GHCR.
  -d, --dir <path>           Remote deploy directory (env: DEPLOY_DIR, default: /opt/tunaique-cloud)
  -p, --port <port>          SSH port (env: DEPLOY_PORT, default: 22)
  -i, --key <path>           SSH private key file (env: DEPLOY_KEY)
  -o, --owner <owner>        GHCR owner/org, lowercased (env: GHCR_OWNER; auto-detected from .env or git origin)
  -t, --tag <tag>            Image tag to push/deploy (env: IMAGE_TAG; default: short git SHA)
      --platform <platform>  Target Docker platform (env: PLATFORM, default: linux/amd64)
      --also-latest          Also tag and push :latest alongside :<tag>
      --skip-build           Skip docker buildx build/push; deploy existing image tag via SSH
      --dry-run              Print commands without executing them
  -h, --help                 Show this help

Optional environment variables:
  GHCR_TOKEN                 Personal access token (read:packages) piped to remote `docker login ghcr.io`
  GHCR_USER                  Username for remote `docker login ghcr.io` (defaults to GHCR_OWNER)
  VITE_GA_MEASUREMENT_ID     Passed as build-arg to web/Dockerfile (auto-read from .env if unset)
EOF
}

fail() {
  echo "deploy: $*" >&2
  exit 1
}

read_dotenv_var() {
  local key=$1
  [ -f .env ] || return 0
  local line
  line=$(grep -E "^${key}=" .env | tail -n1 || true)
  [ -n "$line" ] || return 0
  line=${line#"${key}="}
  # Strip matching surrounding quotes if present.
  line=${line#\"}; line=${line%\"}
  line=${line#\'}; line=${line%\'}
  printf '%s' "$line"
}

detect_git_owner() {
  local url
  url=$(git remote get-url origin 2>/dev/null || true)
  case "$url" in
    git@github.com:*/*)
      url=${url#git@github.com:}
      printf '%s' "${url%%/*}"
      ;;
    https://github.com/*/*)
      url=${url#https://github.com/}
      printf '%s' "${url%%/*}"
      ;;
  esac
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    -H|--host)
      [ "$#" -ge 2 ] || fail "missing value for $1"
      DEPLOY_HOST=$2; shift 2 ;;
    -d|--dir)
      [ "$#" -ge 2 ] || fail "missing value for $1"
      DEPLOY_DIR=$2; shift 2 ;;
    -p|--port)
      [ "$#" -ge 2 ] || fail "missing value for $1"
      DEPLOY_PORT=$2; shift 2 ;;
    -i|--key)
      [ "$#" -ge 2 ] || fail "missing value for $1"
      DEPLOY_KEY=$2; shift 2 ;;
    -o|--owner)
      [ "$#" -ge 2 ] || fail "missing value for $1"
      GHCR_OWNER=$2; shift 2 ;;
    -t|--tag)
      [ "$#" -ge 2 ] || fail "missing value for $1"
      IMAGE_TAG=$2; shift 2 ;;
    --platform)
      [ "$#" -ge 2 ] || fail "missing value for $1"
      PLATFORM=$2; shift 2 ;;
    --also-latest)
      ALSO_LATEST=true; shift ;;
    --skip-build)
      SKIP_BUILD=true; shift ;;
    --dry-run)
      DRY_RUN=true; shift ;;
    -h|--help)
      usage; exit 0 ;;
    *)
      fail "unknown argument: $1 (try --help)" ;;
  esac
done

if [ -z "$DEPLOY_HOST" ] && [ "$SKIP_BUILD" = true ]; then
  usage
  fail "nothing to do: --skip-build requires --host (or DEPLOY_HOST)"
fi

if [ -z "$GHCR_OWNER" ]; then
  GHCR_OWNER=$(read_dotenv_var GHCR_OWNER)
fi
if [ -z "$GHCR_OWNER" ] || [ "$GHCR_OWNER" = "your-github-username" ]; then
  GHCR_OWNER=$(detect_git_owner)
fi
[ -n "$GHCR_OWNER" ] || fail "GHCR_OWNER is required (pass --owner or set GHCR_OWNER in .env)"
# GHCR requires lowercase image names.
GHCR_OWNER=$(printf '%s' "$GHCR_OWNER" | tr '[:upper:]' '[:lower:]')
GHCR_USER=${GHCR_USER:-$GHCR_OWNER}

if [ -z "$VITE_GA_MEASUREMENT_ID" ]; then
  VITE_GA_MEASUREMENT_ID=$(read_dotenv_var VITE_GA_MEASUREMENT_ID)
fi

if [ -z "$IMAGE_TAG" ]; then
  SHA=$(git rev-parse --short HEAD 2>/dev/null || true)
  [ -n "$SHA" ] || fail "IMAGE_TAG is required (could not determine git commit SHA)"
  IMAGE_TAG="sha-${SHA}"
fi

API_IMAGE="ghcr.io/${GHCR_OWNER}/tunaique-cloud-api"
WEB_IMAGE="ghcr.io/${GHCR_OWNER}/tunaique-cloud-web"

SSH_OPTS=(-p "$DEPLOY_PORT" -o StrictHostKeyChecking=accept-new)
SCP_OPTS=(-P "$DEPLOY_PORT" -o StrictHostKeyChecking=accept-new)
if [ -n "$DEPLOY_KEY" ]; then
  SSH_OPTS+=(-i "$DEPLOY_KEY")
  SCP_OPTS+=(-i "$DEPLOY_KEY")
fi

run() {
  if [ "$DRY_RUN" = true ]; then
    echo "[dry-run] $*"
  else
    "$@"
  fi
}

if [ -n "$DEPLOY_HOST" ]; then
  echo "==> Target:   ${DEPLOY_HOST}:${DEPLOY_DIR}"
else
  echo "==> Target:   GHCR push only (no --host given)"
fi
echo "==> Images:   ${API_IMAGE}:${IMAGE_TAG}"
echo "              ${WEB_IMAGE}:${IMAGE_TAG}"
echo "==> Platform: ${PLATFORM}"

# 1. Build and push images to GHCR.
if [ "$SKIP_BUILD" = false ]; then
  command -v docker >/dev/null 2>&1 || fail "docker is required to build and push images"

  API_TAGS=(--tag "${API_IMAGE}:${IMAGE_TAG}")
  WEB_TAGS=(--tag "${WEB_IMAGE}:${IMAGE_TAG}")
  if [ "$ALSO_LATEST" = true ]; then
    API_TAGS+=(--tag "${API_IMAGE}:latest")
    WEB_TAGS+=(--tag "${WEB_IMAGE}:latest")
  fi

  echo "==> Building and pushing api image to GHCR..."
  run docker buildx build \
    --platform "$PLATFORM" \
    --file ./Dockerfile \
    --build-arg "VERSION=${IMAGE_TAG}" \
    "${API_TAGS[@]}" \
    --push \
    .

  echo "==> Building and pushing web image to GHCR..."
  run docker buildx build \
    --platform "$PLATFORM" \
    --file ./web/Dockerfile \
    --build-arg "VITE_GA_MEASUREMENT_ID=${VITE_GA_MEASUREMENT_ID}" \
    "${WEB_TAGS[@]}" \
    --push \
    ./web
else
  echo "==> Skipping build & push (--skip-build)"
fi

if [ -z "$DEPLOY_HOST" ]; then
  echo "==> Done! Pushed ${IMAGE_TAG} to GHCR"
  exit 0
fi

# 2. Ensure remote directory exists and sync compose + Caddyfile (never overwrites remote .env).
echo "==> Preparing remote directory and syncing docker-compose.yml + Caddyfile..."
run ssh "${SSH_OPTS[@]}" "$DEPLOY_HOST" "mkdir -p '${DEPLOY_DIR}' '${DEPLOY_DIR}/updates'"
run scp "${SCP_OPTS[@]}" docker-compose.yml Caddyfile "${DEPLOY_HOST}:${DEPLOY_DIR}/"

# 3. Optionally authenticate remote Docker against GHCR using GHCR_TOKEN over stdin.
if [ -n "${GHCR_TOKEN:-}" ]; then
  echo "==> Logging remote Docker in to ghcr.io as ${GHCR_USER}..."
  if [ "$DRY_RUN" = true ]; then
    echo "[dry-run] ssh ${SSH_OPTS[*]} ${DEPLOY_HOST} docker login ghcr.io -u ${GHCR_USER} --password-stdin"
  else
    printf '%s' "$GHCR_TOKEN" | ssh "${SSH_OPTS[@]}" "$DEPLOY_HOST" \
      "docker login ghcr.io -u '${GHCR_USER}' --password-stdin"
  fi
fi

# 4. Pull and restart stack on remote host.
echo "==> Pulling images and restarting services on ${DEPLOY_HOST}..."
REMOTE_CMD=$(cat <<EOF
set -euo pipefail
cd '${DEPLOY_DIR}'
if [ ! -f .env ]; then
  echo "deploy(remote): missing ${DEPLOY_DIR}/.env — copy .env.example and set required secrets first" >&2
  exit 1
fi
export GHCR_OWNER='${GHCR_OWNER}'
export IMAGE_TAG='${IMAGE_TAG}'
export APP_VERSION='${IMAGE_TAG}'
docker compose pull api web
docker compose up -d --remove-orphans
docker compose ps
EOF
)

if [ "$DRY_RUN" = true ]; then
  echo "[dry-run] ssh ${SSH_OPTS[*]} ${DEPLOY_HOST} bash -s <<'EOF'"
  echo "$REMOTE_CMD"
  echo "EOF"
else
  ssh "${SSH_OPTS[@]}" "$DEPLOY_HOST" "bash -s" <<<"$REMOTE_CMD"
fi

echo "==> Done! Deployed ${IMAGE_TAG} to ${DEPLOY_HOST}:${DEPLOY_DIR}"
