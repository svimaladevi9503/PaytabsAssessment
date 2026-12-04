#!/usr/bin/env bash
# Assessment Docker demonstration: host 8080 -> container 80.
set -euo pipefail
command -v docker >/dev/null 2>&1 || { echo "Docker is not installed." >&2; exit 1; }
if docker container inspect nginx >/dev/null 2>&1; then
  echo "Container nginx already exists. Inspect/remove it deliberately before retrying." >&2
  exit 1
fi
docker run -d --name nginx -p 8080:80 nginx
echo "Verify with: docker ps; docker logs nginx; curl -I http://localhost:8080"
