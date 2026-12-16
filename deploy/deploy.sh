#!/bin/bash
# Runs ON the EC2 instance (sent by GitHub Actions through SSM Run Command).
# Usage: deploy.sh <production|staging> <image-tag> <registry> <region>
set -euo pipefail

STACK="$1" TAG="$2" REGISTRY="$3" AWS_REGION="$4"
case "$STACK" in production|staging) ;; *) echo "bad stack: $STACK" >&2; exit 2 ;; esac
[[ "$TAG" =~ ^[A-Za-z0-9._-]+$ ]] || { echo "bad tag: $TAG" >&2; exit 2; }

cd /opt/hendrix
ENV_FILE="/opt/hendrix/$STACK.env"

# Secrets: /hendrix/<stack>/<NAME> in Parameter Store → NAME=value, readable by root only.
umask 077
aws ssm get-parameters-by-path --region "$AWS_REGION" --path "/hendrix/$STACK/" \
  --with-decryption --recursive --query 'Parameters[].[Name,Value]' --output text |
  while IFS=$'\t' read -r name value; do printf '%s=%s\n' "${name##*/}" "$value"; done > "$ENV_FILE.tmp"
mv "$ENV_FILE.tmp" "$ENV_FILE"

aws ecr get-login-password --region "$AWS_REGION" | docker login --username AWS --password-stdin "$REGISTRY"

# Shared HTTPS proxy (creates the "edge" network the stacks join). No-op if already running.
DOMAIN=$(aws ssm get-parameter --region "$AWS_REGION" --name /hendrix/shared/DOMAIN --query Parameter.Value --output text)
DOMAIN="$DOMAIN" docker compose -p hendrix-proxy -f proxy.yaml up -d

export STACK TAG REGISTRY AWS_REGION ENV_FILE
docker compose -p "hendrix-$STACK" -f compose.yaml pull
docker compose -p "hendrix-$STACK" -f compose.yaml up -d --remove-orphans --wait --wait-timeout 120
docker image prune -f >/dev/null
echo "deployed $STACK at $TAG"
