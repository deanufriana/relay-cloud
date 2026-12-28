#!/usr/bin/env bash
set -euo pipefail

# Build & push api + web images to GHCR, and optionally deploy via SSH.

cd "$(dirname "${BASH_SOURCE[0]}")/.."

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

  -H, --host <user@host>     SSH target (omit to push to GHCR only)
  -d, --dir <path>           Remote dir (default: /opt/tunaique-cloud)
  -p, --port <port>          SSH port (default: 22)
  -i, --key <path>           SSH private key
  -o, --owner <owner>        GHCR owner (default: .env or git origin)
  -t, --tag <tag>            Image tag (default: sha-<short>)
      --platform <platform>  Docker platform (default: linux/amd64)
      --also-latest          Also push :latest
      --skip-build           Deploy existing tag without building
      --dry-run              Print commands only
  -h, --help                 Show this help

Env: GHCR_TOKEN, GHCR_USER, VITE_GA_MEASUREMENT_ID
EOF
}

fail() { echo "deploy: $*" >&2; exit 1; }

read_env() {
  [ -f .env ] || return 0
  local line
  line=$(grep -E "^${1}=" .env | tail -n1 || true)
  line=${line#"${1}="}
  line=${line#\"}; line=${line%\"}
  line=${line#\'}; line=${line%\'}
  printf '%s' "$line"
}

git_owner() {
  local url
  url=$(git remote get-url origin 2>/dev/null || true)
  case "$url" in
    git@github.com:*/*) url=${url#git@github.com:}; printf '%s' "${url%%/*}" ;;
    https://github.com/*/*) url=${url#https://github.com/}; printf '%s' "${url%%/*}" ;;
  esac
}

run() {
  if [ "$DRY_RUN" = true ]; then echo "[dry-run] $*"; else "$@"; fi
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    -H|--host)     [ "$#" -ge 2 ] || fail "missing value for $1"; DEPLOY_HOST=$2; shift 2 ;;
    -d|--dir)      [ "$#" -ge 2 ] || fail "missing value for $1"; DEPLOY_DIR=$2; shift 2 ;;
    -p|--port)     [ "$#" -ge 2 ] || fail "missing value for $1"; DEPLOY_PORT=$2; shift 2 ;;
    -i|--key)      [ "$#" -ge 2 ] || fail "missing value for $1"; DEPLOY_KEY=$2; shift 2 ;;
    -o|--owner)    [ "$#" -ge 2 ] || fail "missing value for $1"; GHCR_OWNER=$2; shift 2 ;;
    -t|--tag)      [ "$#" -ge 2 ] || fail "missing value for $1"; IMAGE_TAG=$2; shift 2 ;;
    --platform)    [ "$#" -ge 2 ] || fail "missing value for $1"; PLATFORM=$2; shift 2 ;;
    --also-latest) ALSO_LATEST=true; shift ;;
    --skip-build)  SKIP_BUILD=true; shift ;;
    --dry-run)     DRY_RUN=true; shift ;;
    -h|--help)     usage; exit 0 ;;
    *)             fail "unknown argument: $1" ;;
  esac
done

[ -n "$DEPLOY_HOST" ] || [ "$SKIP_BUILD" = false ] || fail "--skip-build requires --host"

[ -n "$GHCR_OWNER" ] || GHCR_OWNER=$(read_env GHCR_OWNER)
[ -n "$GHCR_OWNER" ] && [ "$GHCR_OWNER" != "your-github-username" ] || GHCR_OWNER=$(git_owner)
[ -n "$GHCR_OWNER" ] || fail "GHCR_OWNER is required"
GHCR_OWNER=$(printf '%s' "$GHCR_OWNER" | tr '[:upper:]' '[:lower:]')
GHCR_USER=${GHCR_USER:-$GHCR_OWNER}

[ -n "$VITE_GA_MEASUREMENT_ID" ] || VITE_GA_MEASUREMENT_ID=$(read_env VITE_GA_MEASUREMENT_ID)

if [ -z "$IMAGE_TAG" ]; then
  SHA=$(git rev-parse --short HEAD 2>/dev/null || true)
  [ -n "$SHA" ] || fail "IMAGE_TAG is required"
  IMAGE_TAG="sha-${SHA}"
fi

API_IMAGE="ghcr.io/${GHCR_OWNER}/tunaique-cloud-api"
WEB_IMAGE="ghcr.io/${GHCR_OWNER}/tunaique-cloud-web"

echo "==> ${API_IMAGE}:${IMAGE_TAG} (${PLATFORM})"
echo "==> ${WEB_IMAGE}:${IMAGE_TAG} (${PLATFORM})"

if [ "$SKIP_BUILD" = false ]; then
  command -v docker >/dev/null 2>&1 || fail "docker is required"
  API_TAGS=(--tag "${API_IMAGE}:${IMAGE_TAG}")
  WEB_TAGS=(--tag "${WEB_IMAGE}:${IMAGE_TAG}")
  if [ "$ALSO_LATEST" = true ]; then
    API_TAGS+=(--tag "${API_IMAGE}:latest")
    WEB_TAGS+=(--tag "${WEB_IMAGE}:latest")
  fi

  run docker buildx build --platform "$PLATFORM" -f ./Dockerfile \
    --build-arg "VERSION=${IMAGE_TAG}" "${API_TAGS[@]}" --push .
  run docker buildx build --platform "$PLATFORM" -f ./web/Dockerfile \
    --build-arg "VITE_GA_MEASUREMENT_ID=${VITE_GA_MEASUREMENT_ID}" "${WEB_TAGS[@]}" --push ./web
fi

[ -n "$DEPLOY_HOST" ] || { echo "==> Done (GHCR push only)"; exit 0; }

SSH_OPTS=(-p "$DEPLOY_PORT" -o StrictHostKeyChecking=accept-new)
SCP_OPTS=(-P "$DEPLOY_PORT" -o StrictHostKeyChecking=accept-new)
[ -z "$DEPLOY_KEY" ] || { SSH_OPTS+=(-i "$DEPLOY_KEY"); SCP_OPTS+=(-i "$DEPLOY_KEY"); }

run ssh "${SSH_OPTS[@]}" "$DEPLOY_HOST" "mkdir -p '${DEPLOY_DIR}/updates'"
run scp "${SCP_OPTS[@]}" docker-compose.yml Caddyfile "${DEPLOY_HOST}:${DEPLOY_DIR}/"

if [ -n "${GHCR_TOKEN:-}" ]; then
  if [ "$DRY_RUN" = true ]; then
    echo "[dry-run] ssh ${SSH_OPTS[*]} ${DEPLOY_HOST} docker login ghcr.io -u ${GHCR_USER} --password-stdin"
  else
    printf '%s' "$GHCR_TOKEN" | ssh "${SSH_OPTS[@]}" "$DEPLOY_HOST" \
      "docker login ghcr.io -u '${GHCR_USER}' --password-stdin"
  fi
fi

REMOTE_CMD=$(cat <<EOF
set -euo pipefail
cd '${DEPLOY_DIR}'
[ -f .env ] || { echo "deploy(remote): missing ${DEPLOY_DIR}/.env" >&2; exit 1; }
export GHCR_OWNER='${GHCR_OWNER}' IMAGE_TAG='${IMAGE_TAG}' APP_VERSION='${IMAGE_TAG}'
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

echo "==> Done (${DEPLOY_HOST}:${DEPLOY_DIR})"
