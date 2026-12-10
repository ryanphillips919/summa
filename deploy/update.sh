#!/usr/bin/env bash
# Run as root on the Summa instance. The image must already have been pushed to ECR.
set -Eeuo pipefail
image=${1:?Expected an ECR image digest}
region=us-east-2
registry=885191629618.dkr.ecr.us-east-2.amazonaws.com
[[ "$image" =~ ^885191629618\.dkr\.ecr\.us-east-2\.amazonaws\.com/summa@sha256:[a-f0-9]{64}$ ]] || { echo 'Invalid image digest' >&2; exit 1; }
exec 9>/run/lock/summa-deploy.lock
flock -n 9 || { echo 'Another deployment is running' >&2; exit 1; }
aws ecr get-login-password --region "$region" | docker login --username AWS --password-stdin "$registry" >/dev/null
docker pull "$image"
install -d -m 0700 /opt/summa/backups
existing=false
was_running=false
if docker container inspect summa >/dev/null 2>&1; then
  existing=true
  if [[ $(docker inspect -f '{{.State.Running}}' summa) == true ]]; then
    was_running=true
    docker stop -t 30 summa >/dev/null
  fi
fi
if [[ -n $(find /opt/summa/data -mindepth 1 -maxdepth 1 -print -quit) ]]; then
  backup="/opt/summa/backups/data-$(date -u +%Y%m%dT%H%M%SZ)-$(cat /proc/sys/kernel/random/uuid).tar.gz"
  if ! tar -C /opt/summa -czf "$backup" data; then
    echo 'Backup failed; attempting to restart the existing container' >&2
    if [[ "$was_running" == true ]]; then docker start summa >/dev/null || true; fi
    exit 1
  fi
  if ! tar -tzf "$backup" >/dev/null; then
    echo 'Backup verification failed; attempting to restart the existing container' >&2
    if [[ "$was_running" == true ]]; then docker start summa >/dev/null || true; fi
    exit 1
  fi
  echo "Backed up stopped data directory to $backup"
fi
if [[ "$existing" == true ]]; then docker rm summa >/dev/null; fi
docker run -d --name summa --restart unless-stopped \
  --env AWS_REGION="$region" --publish 127.0.0.1:8080:8080 \
  --mount type=bind,src=/opt/summa/data,dst=/app/data "$image" >/dev/null
for i in $(seq 1 90); do
  if curl --fail --silent --max-time 2 http://127.0.0.1:8080/health >/dev/null; then
    echo "Summa is healthy on the instance: $image"
    exit 0
  fi
  if [[ $(docker inspect -f '{{.State.Running}}' summa) != true ]]; then break; fi
  sleep 2
done
echo 'New container did not become healthy. Inspect its logs; do not roll back migrations without assessing the backup.' >&2
docker logs --tail 80 summa >&2 || true
exit 1
