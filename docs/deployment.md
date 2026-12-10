# Summa main deployment

This deployment uses the existing `summa` ECR repository and Cloudflare tunnel,
a separate `summa-main` CloudFormation stack, and one EC2 instance in
`us-east-2`. The security group has no inbound rules; Docker binds the app to
`127.0.0.1:8080`. For the December 2026 demo, the existing Cloudflare Access application has a
Bypass policy for Everyone: anyone with the URL can reach and change the shared
fictional demo data. Summa's routes do not currently enforce application login
or organization membership. Do not put real accounting data or credentials in
the demo; Google sign-in does not protect these routes. Restore a restrictive
Access policy before using the app for anything that requires privacy.

The instance role reads `/summa/oidc/settings` from Parameter Store directly.
The JSON must contain the four `OIDC_` values documented in the README. The
Google issuer is `https://accounts.google.com` and the redirect is
`https://app.summabooks.app/auth/callback`. The instance also reads the existing
`/summa/cloudflare/tunnel-token`; neither secret belongs in GitHub or the image.
The instance uses IMDSv2 with hop limit 2 so the container can use its instance
role; the role can also read the tunnel token. Treat Docker access and code
running in the container as trusted with those permissions.

## Redeploy

The GitHub Actions workflow runs the existing checks, builds a Docker image,
pushes a commit-tagged image to ECR, and uses Systems Manager to run
`deploy/update.sh` with its immutable digest. It runs on a push to `main`, or
from **Actions → Summa CI → Run workflow** with `main` selected. The workflow defaults to the current stack’s role and instance. If either is
replaced, set the repository Actions variables `SUMMA_AWS_ROLE_ARN` and
`SUMMA_EC2_INSTANCE_ID` to the new stack outputs. AWS
trusts only the `main` ref of `ryanphillips919/summa`. Anyone able to push a
workflow or code to that ref can deploy code with access to the instance role;
protect the branch and repository accordingly.

The update script pulls the new image before stopping the old container. It
stops the app, backs up and verifies the complete `data` directory, and then
starts the new image on the same directory. Backups are kept under
`/opt/summa/backups`; there is a brief interruption. The app applies pending
SQLite migrations on startup. If startup fails, inspect the container logs and
the backup before choosing a recovery; do not blindly run an older binary
against a migrated database. The script does not automatically restore a backup.

SQLite, its WAL files, and embedded NATS data are under `/opt/summa/data` on the
instance's encrypted root EBS volume. The volume is configured to survive
instance termination, but it is in one availability zone and the local backups
share the same volume. Take and verify EBS snapshots separately, especially
before risky migrations; retaining the volume or an archive on that volume is
not an independent backup. Monitor free space: backups are not automatically
deleted. A replacement instance requires deliberate attachment and mounting of
the retained volume; do not format it. The older presentation stack and its
unattached volume are separate and must not be deleted or overwritten.

## Provisioning and checks

`deploy/cloudformation.yaml` provisions the server and GitHub OIDC role. It
installs cloudflared but intentionally leaves `summa-cloudflared` disabled.
Before enabling it, verify the existing tunnel's hostname route and Access
policy, and that no other active connector would serve traffic from a different
server. The current Everyone bypass is an explicit demo-day choice and makes the
whole app public. Coordinate
with the team: two connectors to the same tunnel can split traffic. Start the
service only after the app is healthy on localhost and those checks pass:

```sh
sudo systemctl enable --now summa-cloudflared
sudo systemctl status summa-cloudflared
curl -fsS http://127.0.0.1:8080/health
```

Use Systems Manager Session Manager or Run Command to operate the instance.
Verify that the public site reaches Northstar and test Google sign-in. With the
current Everyone bypass, no Cloudflare Access login is expected. The
seeded Northstar database has no demo login, and Google sign-in creates or links
an identity but does not assign that user to Northstar. Do not expose the origin
or bypass Access to work around a login failure.

## Reset Northstar without discarding the current data

In GitHub, open **Actions → Reset Northstar demo → Run workflow**, select
`main`, and run it. This briefly stops the app, moves the entire existing data
directory contents—including SQLite, WAL files and NATS state—into a unique
`/opt/summa/archives/reset-.../data` directory, and starts the app on the same
empty data directory. Startup creates a new fictional Northstar database. The
workflow checks that it has 12 customers and 24 invoices and prints the archive
path. Previous data and sessions are retained in that archive; active sessions
are reset. Archives use disk space and are not automatically removed. The reset
shares a lock with deployment. If anything fails, inspect both the printed
archive and `/opt/summa/data` before taking further action.

To recover a previous archive, connect with Systems Manager, use a root shell,
and replace `ARCHIVE_DATA_PATH` with the exact printed path. This preserves the
current dataset in a second archive before copying the selected one back. It
briefly interrupts the app and resets live sessions. Coordinate with anyone
using the demo.

```bash
set -euo pipefail
exec 9>/run/lock/summa-deploy.lock
flock -n 9
old=ARCHIVE_DATA_PATH
test -f "$old/northstar-demo.db"
current=$(mktemp -d /opt/summa/archives/before-restore-XXXXXXXX)
docker stop -t 30 summa
shopt -s dotglob nullglob
files=(/opt/summa/data/*)
if ((${#files[@]})); then mv -t "$current" -- "${files[@]}"; fi
cp -a "$old/." /opt/summa/data/
docker start summa
echo "Previous live state preserved at $current"
```

If copying or startup fails, leave both archives intact and inspect them before
retrying; the app may need to be restarted manually.
