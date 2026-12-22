#!/usr/bin/env bash
set -euo pipefail

image="registratura-smoke:$(date +%s)-$$"
container=""
invalid_config=""
invalid_container=""
restart_config=""
cleanup() {
  result=$?
  trap - EXIT
  if [[ -n "$container" ]]; then
    if [[ "$result" -ne 0 ]]; then docker logs "$container" >&2 || true; fi
    docker rm --force "$container" >/dev/null 2>&1 || true
  fi
  if [[ -n "$invalid_config" ]]; then rm -f -- "$invalid_config"; fi
  if [[ -n "$invalid_container" ]]; then
    docker rm --force "$invalid_container" >/dev/null 2>&1 || true
  fi
  if [[ -n "$restart_config" ]]; then rm -f -- "$restart_config"; fi
  docker image rm "$image" >/dev/null 2>&1 || true
  exit "$result"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

docker info >/dev/null
bash scripts/docker-build.sh "$image"
container="$(docker run --detach --rm --read-only --cap-drop ALL \
  --security-opt no-new-privileges --publish 127.0.0.1::8080 "$image")"
address="$(docker port "$container" 8080/tcp)"
node scripts/http-smoke.mjs "http://$address"
docker rm --force "$container" >/dev/null
container=""

# Render supplies PORT at runtime, so the same image must serve on that port.
container="$(docker run --detach --rm --read-only --cap-drop ALL \
  --security-opt no-new-privileges --env PORT=18080 --publish 127.0.0.1::18080 "$image")"
address="$(docker port "$container" 18080/tcp)"
node scripts/http-smoke.mjs "http://$address"
docker rm --force "$container" >/dev/null
container=""

# An explicit invalid config must terminate the production process rather than
# fall back to defaults and expose a listener.
invalid_config="$(mktemp)"
chmod 0644 "$invalid_config"
printf '%s\n' '{"ownerTimeZone":"No/Such_Zone"}' > "$invalid_config"
invalid_container="invalid-config-$(date +%s)-$$"
if timeout 10s docker run --name "$invalid_container" --rm --network none \
  --read-only --cap-drop ALL --security-opt no-new-privileges \
  --mount "type=bind,source=$invalid_config,target=/schedule.json,readonly" \
  --env REGISTRATURA_CONFIG=/schedule.json "$image" >/dev/null 2>&1; then
  echo "Invalid explicit config unexpectedly started the container" >&2
  exit 1
else
  status=$?
  if [[ "$status" -eq 124 || "$status" -eq 125 ]]; then
    echo "Invalid config container did not exit normally (status $status)" >&2
    exit 1
  fi
fi

# The file is bind-mounted by inode; the restart test updates it in place.
restart_config="$(mktemp)"
chmod 0644 "$restart_config"
printf '%s\n' '{"ownerTimeZone":"UTC"}' > "$restart_config"
container="$(docker run --detach --read-only --cap-drop ALL \
  --security-opt no-new-privileges --publish 127.0.0.1::8080 \
  --mount "type=bind,source=$restart_config,target=/schedule.json,readonly" \
  --env REGISTRATURA_CONFIG=/schedule.json "$image")"
node scripts/restart-smoke.mjs "$container" "$restart_config"
