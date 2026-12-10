#!/usr/bin/env bash
# Run as root on the deployment instance; preserve all previous runtime state.
set -Eeuo pipefail
exec 9>/run/lock/summa-deploy.lock
flock -n 9 || { echo 'Another Summa operation is running' >&2; exit 1; }
[[ -d /opt/summa/data && ! -L /opt/summa/data ]] || { echo 'Expected data directory is missing or a symlink' >&2; exit 1; }
[[ -f /opt/summa/data/northstar-demo.db ]] || { echo 'Expected Northstar database not found; refusing reset' >&2; exit 1; }
[[ $(docker inspect -f '{{.State.Running}}' summa) == true ]] || { echo 'Summa must be running before reset' >&2; exit 1; }
mount=$(docker inspect -f '{{range .Mounts}}{{if eq .Destination "/app/data"}}{{.Source}}{{end}}{{end}}' summa)
[[ "$mount" == /opt/summa/data ]] || { echo 'Unexpected data mount; refusing reset' >&2; exit 1; }
if docker inspect -f '{{range .Config.Env}}{{println .}}{{end}}' summa | grep -q '^SUMMA_DB='; then
  echo 'SUMMA_DB is explicitly set; refusing to reset a different database' >&2
  exit 1
fi
install -d -m 0700 /opt/summa/archives
archive="/opt/summa/archives/reset-$(date -u +%Y%m%dT%H%M%SZ)-$(cat /proc/sys/kernel/random/uuid)"
mkdir -m 0700 "$archive"
mkdir -m 0700 "$archive/data"
echo "Previous runtime state will be preserved under $archive/data"
recovery() {
  echo "Reset failed. The previous state is preserved in $archive/data; some files may remain in /opt/summa/data. Inspect both before recovering." >&2
}
trap 'status=$?; if (( status != 0 )); then recovery; fi' EXIT
docker stop -t 30 summa >/dev/null
shopt -s dotglob nullglob
files=(/opt/summa/data/*)
((${#files[@]} > 0)) || { echo 'Data directory unexpectedly empty' >&2; exit 1; }
mv -t "$archive/data" -- "${files[@]}"
docker start summa >/dev/null
healthy=false
for i in $(seq 1 90); do
  if curl --fail --silent --max-time 2 http://127.0.0.1:8080/health >/dev/null; then healthy=true; break; fi
  if [[ $(docker inspect -f '{{.State.Running}}' summa) != true ]]; then break; fi
  sleep 2
done
[[ "$healthy" == true ]] || { echo 'Fresh app did not become healthy; inspect the container and archived state' >&2; exit 1; }
python3 - <<'PY'
import sqlite3
with sqlite3.connect('file:/opt/summa/data/northstar-demo.db?mode=ro', uri=True) as db:
    name = db.execute('SELECT name FROM organizations WHERE id = 1').fetchone()
    customers = db.execute('SELECT count(*) FROM customers').fetchone()[0]
    invoices = db.execute('SELECT count(*) FROM invoices').fetchone()[0]
    if name != ('Northstar Equipment & Supply',) or customers != 12 or invoices != 24:
        raise SystemExit('Fresh dataset did not have the expected Northstar records')
    print(f'Fresh Northstar dataset is healthy: {customers} customers and {invoices} invoices')
PY
trap - EXIT
echo "Previous state preserved at $archive/data"
