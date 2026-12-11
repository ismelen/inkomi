#!/usr/bin/env bash
# Deploys the Inkomi api with Docker Compose on the Oracle server. Run over SSH by
# .github/workflows/deploy-api.yml after the pipeline pushed the images to the registry.
#
#   deploy.sh --tag <tag> --registry ghcr.io/<owner> [--run <id>]
#   env: GHCR_USER / GHCR_TOKEN (optional) to log in to the registry
#
# The stack lives in ~/inkomi/back/api (API_DIR): docker-compose.yml (copied from this script's
# folder), .env and firebase.json (prepared by hand, see deploy/SERVERS.md) and data/.
#
# Steps:
#   0. Once: moves the old stack (~/inkomi/back/monolith, project inkomi-monolith) to API_DIR.
#   1. Uploads the preview samples to R2 when they changed.
#   2. Sandbox: starts the new image as a throwaway compose project (its own data dir and network)
#      and runs the e2e tests against it. It is removed afterwards, whatever the result.
#   3. Production: starts the new image and waits for its healthcheck; on failure it goes back to
#      the previous tag.
set -euo pipefail

API_DIR="${API_DIR:-$HOME/inkomi/back/api}"
OLD_DIR="${OLD_DIR:-$HOME/inkomi/back/monolith}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT="inkomi-api"
HEALTH_TIMEOUT="${HEALTH_TIMEOUT:-180}"

TAG=""
REGISTRY=""
RUN_ID="$(date +%s)"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --tag) TAG="$2"; shift 2 ;;
    --registry) REGISTRY="$2"; shift 2 ;;
    --run) RUN_ID="$2"; shift 2 ;;
    *) echo "unknown argument $1" >&2; exit 2 ;;
  esac
done
[[ -n "$TAG" && -n "$REGISTRY" ]] || { echo "--tag and --registry are required" >&2; exit 2; }
# every compose call interpolates them (the rollback overrides TAG inline)
export REGISTRY TAG

log() { printf '\n==> %s\n' "$*"; }
warn() { printf 'WARNING: %s\n' "$*" >&2; }

# docker runs as the deploy user when it is in the docker group, otherwise through sudo -n.
if docker info >/dev/null 2>&1; then
  DOCKER=(docker)
else
  DOCKER=(sudo -n docker)
fi

compose() { "${DOCKER[@]}" compose --project-directory "$API_DIR" -f "$API_DIR/docker-compose.yml" "$@"; }

# ─── migration from the old name ─────────────────────────────────────────────────────────

# migrate_old_stack moves the stack deployed as "monolith" to API_DIR: it stops the old compose
# project (the data is a bind mount and moves with the folder), renames MONOLITH_DOMAIN in
# .deploy.env and tags the deployed image with the new name so the rollback still has it.
migrate_old_stack() {
  [[ -d "$OLD_DIR" ]] || return 0
  if [[ -e "$API_DIR" ]]; then
    if [[ -f "$API_DIR/.env" || -f "$API_DIR/.deployed-tag" ]]; then
      warn "both $OLD_DIR and $API_DIR hold a stack: nothing moved, remove the one that isn't used"
      return 0
    fi
    # the legacy api (and a previous failed run) used this folder without a .env: keep it aside
    local legacy
    legacy="$API_DIR-legacy-$(date +%Y%m%d%H%M%S)"
    warn "$API_DIR is not this stack (no .env): moving it to $legacy"
    mv "$API_DIR" "$legacy"
  fi
  log "Moving $OLD_DIR to $API_DIR"
  if [[ -f "$OLD_DIR/docker-compose.yml" ]]; then
    "${DOCKER[@]}" compose -p inkomi-monolith --project-directory "$OLD_DIR" -f "$OLD_DIR/docker-compose.yml" down --remove-orphans \
      || warn "the old stack could not be stopped"
  fi
  mv "$OLD_DIR" "$API_DIR"
  rm -f "$API_DIR/docker-compose.yml"
  if [[ -f "$API_DIR/.deploy.env" ]]; then
    sed -i 's/^MONOLITH_DOMAIN=/API_DOMAIN=/' "$API_DIR/.deploy.env"
  fi
  if [[ -f "$API_DIR/.deployed-tag" ]]; then
    local previous
    previous="$(cat "$API_DIR/.deployed-tag")"
    "${DOCKER[@]}" tag "$REGISTRY/inkomi-monolith:$previous" "$REGISTRY/inkomi-api:$previous" 2>/dev/null \
      || warn "image inkomi-monolith:$previous not found: no rollback for this deploy"
  fi
}

# prepare_stack copies the compose file next to the .env and loads the per-server settings
# (API_DOMAIN) kept in .deploy.env.
prepare_stack() {
  mkdir -p "$API_DIR"
  cp "$SCRIPT_DIR/docker-compose.yml" "$API_DIR/docker-compose.yml"
  if [[ -f "$API_DIR/.deploy.env" ]]; then
    set -a
    # shellcheck source=/dev/null
    source "$API_DIR/.deploy.env"
    set +a
  fi
}

# ─── checks ──────────────────────────────────────────────────────────────────────────────

check_host() {
  "${DOCKER[@]}" info >/dev/null || { echo "docker is not reachable (add the deploy user to the docker group)" >&2; exit 1; }
  [[ -f "$API_DIR/.env" ]] || { echo "$API_DIR/.env not found (see back/api/.env.example)" >&2; exit 1; }
  local var missing=()
  for var in JWT_PRIVATE_KEY JWT_PUBLIC_KEY TOKEN_ENCRYPTION_KEY GOOGLE_CLIENT_IDS R2_ACCOUNT_ID R2_ACCESS_KEY_ID R2_SECRET_ACCESS_KEY R2_BUCKET_NAME; do
    grep -Eq "^$var=.+" "$API_DIR/.env" || missing+=("$var")
  done
  [[ ${#missing[@]} -eq 0 ]] || { echo "empty in $API_DIR/.env: ${missing[*]}" >&2; exit 1; }
  check_jwt_keys
  if [[ ! -f "$API_DIR/firebase.json" ]]; then
    warn "$API_DIR/firebase.json not found: push notifications can't start"
    echo '{}' > "$API_DIR/firebase.json"
  fi
  "${DOCKER[@]}" network inspect "${CADDY_NETWORK:-caddy_net}" >/dev/null 2>&1 \
    || "${DOCKER[@]}" network create "${CADDY_NETWORK:-caddy_net}" >/dev/null
  mkdir -p "$API_DIR/data"
}

# The access tokens are signed with ML-DSA-65: the private key is the base64 of a 32 byte seed
# (44 characters) and the public key the base64 of 1952 bytes (2604). An RSA PEM left from before
# would keep the api from starting, so it's caught here.
check_jwt_keys() {
  local private public
  private=$(grep -E '^JWT_PRIVATE_KEY=' "$API_DIR/.env" | head -n1 | cut -d= -f2- | tr -d '"'"'"' \r')
  public=$(grep -E '^JWT_PUBLIC_KEY=' "$API_DIR/.env" | head -n1 | cut -d= -f2- | tr -d '"'"'"' \r')
  if [[ ${#private} -ne 44 || ${#public} -ne 2604 ]]; then
    echo "JWT_PRIVATE_KEY / JWT_PUBLIC_KEY in $API_DIR/.env aren't an ML-DSA-65 pair (RSA keys aren't accepted anymore)." >&2
    echo "Generate them with: cd back/api && go run ./cmd/genjwtkeys" >&2
    exit 1
  fi
}

login() {
  if [[ -n "${GHCR_TOKEN:-}" ]]; then
    echo "$GHCR_TOKEN" | "${DOCKER[@]}" login "${REGISTRY%%/*}" -u "${GHCR_USER:-token}" --password-stdin >/dev/null
  fi
}

# ─── samples + sandbox ───────────────────────────────────────────────────────────────────

upload_samples() {
  log "Preview samples"
  REGISTRY="$REGISTRY" TAG="$TAG" compose --profile e2e run --rm --no-deps --entrypoint /app/upload-samples e2e \
    || warn "upload-samples failed: the preview may use stale samples"
}

run_sandbox() {
  local project="$PROJECT-sandbox-$RUN_ID" network="inkomi-sandbox-$RUN_ID" data
  data="$(mktemp -d)"
  # the container runs as uid 10001
  chmod 777 "$data"
  log "Sandbox $project"

  "${DOCKER[@]}" network create "$network" >/dev/null
  local status=0
  sandbox() {
    REGISTRY="$REGISTRY" TAG="$TAG" DATA_PATH="$data" CADDY_NETWORK="$network" \
      API_HOST_PORT="" WEB_HOST_PORT="" SANDBOX_PUBLIC_URL="http://api:3000" \
      compose -p "$project" "$@"
  }
  sandbox --profile e2e run --rm e2e || status=$?

  if [[ $status -ne 0 ]]; then
    log "Sandbox logs"
    sandbox logs --tail 200 api || true
  fi
  sandbox --profile e2e down -v --remove-orphans >/dev/null 2>&1 || true
  "${DOCKER[@]}" network rm "$network" >/dev/null 2>&1 || true
  # the files belong to uid 10001; a leftover temp dir is harmless
  rm -rf "$data" 2>/dev/null || true

  [[ $status -eq 0 ]] || { echo "e2e tests failed in the sandbox: production untouched" >&2; exit 1; }
}

# ─── production ──────────────────────────────────────────────────────────────────────────

wait_healthy() {
  local id deadline=$((SECONDS + HEALTH_TIMEOUT)) health
  id="$(compose ps -q api)"
  while (( SECONDS < deadline )); do
    health="$("${DOCKER[@]}" inspect -f '{{.State.Health.Status}}' "$id" 2>/dev/null || echo unknown)"
    [[ "$health" == "healthy" ]] && return 0
    sleep 3
  done
  return 1
}

# install_caddyfile points a Caddy installed on the host (systemd) at the stack, when
# API_DOMAIN is set in $API_DIR/.deploy.env. A Caddy in docker is configured by
# deploy/servers/setup-oracle.sh instead.
install_caddyfile() {
  local template="$SCRIPT_DIR/Caddyfile" target=/etc/caddy/Caddyfile rendered
  [[ -n "${API_DOMAIN:-}" && -f "$template" && -f "$target" ]] || return 0
  systemctl is-active --quiet caddy || return 0

  rendered="$(mktemp)"
  sed "s/__DOMAIN__/$API_DOMAIN/" "$template" > "$rendered"
  if sudo -n cmp -s "$rendered" "$target"; then
    rm -f "$rendered"
    return 0
  fi
  log "Caddy for $API_DOMAIN"
  if ! caddy validate --adapter caddyfile --config "$rendered" >/dev/null 2>&1; then
    warn "invalid Caddyfile (the post-quantum curves need Caddy >= 2.10): Caddy untouched"
    rm -f "$rendered"
    return 0
  fi
  sudo -n cp "$target" "$target.bak-$(date +%Y%m%d%H%M%S)"
  sudo -n install -m 644 "$rendered" "$target"
  sudo -n systemctl reload caddy || warn "caddy reload failed"
  rm -f "$rendered"
}

deploy_production() {
  local previous=""
  [[ -f "$API_DIR/.deployed-tag" ]] && previous="$(cat "$API_DIR/.deployed-tag")"
  log "Production $TAG (previous: ${previous:-none})"

  REGISTRY="$REGISTRY" TAG="$TAG" compose pull api web
  REGISTRY="$REGISTRY" TAG="$TAG" compose up -d --remove-orphans api web

  if wait_healthy; then
    echo "$TAG" > "$API_DIR/.deployed-tag"
    "${DOCKER[@]}" image prune -f >/dev/null || true
    install_caddyfile
    log "Deployed $TAG"
    return 0
  fi

  REGISTRY="$REGISTRY" TAG="$TAG" compose logs --tail 200 api || true
  if [[ -n "$previous" ]]; then
    warn "api $TAG is not healthy: rolling back to $previous"
    REGISTRY="$REGISTRY" TAG="$previous" compose up -d api web
  fi
  exit 1
}

migrate_old_stack
prepare_stack
check_host
login
upload_samples
run_sandbox
deploy_production
