#!/usr/bin/env bash
set -euo pipefail

# Deploy script for SenjaPOS backend
# Deploys the application to a remote Docker host via SSH and Docker Compose.

SSH_HOST="${SSH_HOST:-${SERVER_HOST:-}}"
SSH_USER="${SSH_USER:-${SERVER_USER:-root}}"
SSH_PORT="${SSH_PORT:-22}"
DEPLOY_PATH="${DEPLOY_PATH:-/opt/senjapos}"

echo "=========================================="
echo "  SenjaPOS Deployment Script"
echo "=========================================="

if [ -z "${SSH_PRIVATE_KEY:-}" ]; then
  echo "Error: SSH_PRIVATE_KEY is not set." >&2
  echo "Please configure SSH_PRIVATE_KEY in GitLab CI/CD Variables." >&2
  exit 1
fi

if [ -z "$SSH_HOST" ]; then
  echo "Error: SSH_HOST (or SERVER_HOST) is not set." >&2
  echo "Please configure SSH_HOST with your server IP/domain in GitLab CI/CD Variables." >&2
  exit 1
fi

echo "Target server: ${SSH_USER}@${SSH_HOST}:${SSH_PORT}"
echo "Deploy path:   ${DEPLOY_PATH}"

# Setup SSH authentication
echo "==> Setting up SSH key..."
which ssh-agent >/dev/null || {
  if command -v apk >/dev/null 2>&1; then
    apk add --no-cache openssh-client rsync bash
  elif command -v apt-get >/dev/null 2>&1; then
    apt-get update -y && apt-get install -y openssh-client rsync bash
  fi
}

eval "$(ssh-agent -s)"

# Handle SSH_PRIVATE_KEY whether provided as a file path or direct string content
if [ -f "$SSH_PRIVATE_KEY" ]; then
  tr -d '\r' < "$SSH_PRIVATE_KEY" | ssh-add -
else
  echo "$SSH_PRIVATE_KEY" | tr -d '\r' | ssh-add -
fi

mkdir -p ~/.ssh
chmod 700 ~/.ssh
ssh-keyscan -p "$SSH_PORT" "$SSH_HOST" >> ~/.ssh/known_hosts 2>/dev/null || true
chmod 644 ~/.ssh/known_hosts

SSH_OPTS="-o StrictHostKeyChecking=accept-new -p ${SSH_PORT}"
SSH_TARGET="${SSH_USER}@${SSH_HOST}"

echo "==> Verifying remote directory..."
ssh ${SSH_OPTS} "${SSH_TARGET}" "mkdir -p ${DEPLOY_PATH}"

echo "==> Syncing application files to server..."
# Synchronize code and compose files, preserving existing remote .env, media uploads and
# published updater artifacts. `--delete` without these exclusions would erase them.
rsync -avz --delete \
  -e "ssh ${SSH_OPTS}" \
  --exclude='.git/' \
  --exclude='.github/' \
  --exclude='.githooks/' \
  --exclude='.agents/' \
  --exclude='bin/' \
  --exclude='data/' \
  --exclude='updates/' \
  --exclude='web/node_modules/' \
  --exclude='web/dist/' \
  --exclude='web/.vite/' \
  --exclude='coverage.out' \
  --exclude='.env' \
  --exclude='*.test' \
  --exclude='*.out' \
  ./ "${SSH_TARGET}:${DEPLOY_PATH}/"

echo "==> Starting Docker containers..."
ssh ${SSH_OPTS} "${SSH_TARGET}" "cd ${DEPLOY_PATH} && \
  if [ ! -f .env ] && [ -f .env.example ]; then \
    echo 'Creating initial .env from .env.example (update secrets as needed)'; \
    cp .env.example .env; \
  fi && \
  docker compose up -d --build --remove-orphans && \
  docker image prune -f && \
  docker compose ps"

echo "=========================================="
echo "  Deployment completed successfully!      "
echo "=========================================="
