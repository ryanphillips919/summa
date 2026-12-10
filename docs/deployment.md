# Summa main deployment

This deployment uses the existing `summa` ECR repository and Cloudflare tunnel,
a separate `summa-main` CloudFormation stack, and one EC2 instance in
`us-east-2`. The security group has no inbound rules; Docker binds the app to
`127.0.0.1:8080`. Cloudflare Access must protect the entire hostname before the
tunnel is enabled. Summa's routes do not currently enforce application login or
organization membership. Do not rely on Google sign-in to protect the data.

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
Before enabling it, verify the existing tunnel's hostname route, the Cloudflare
Access application and its allow policy for the whole hostname, and that no
other active connector would serve traffic from a different server. Coordinate
with the team: two connectors to the same tunnel can split traffic. Start the
service only after the app is healthy on localhost and those checks pass:

```sh
sudo systemctl enable --now summa-cloudflared
sudo systemctl status summa-cloudflared
curl -fsS http://127.0.0.1:8080/health
```

Use Systems Manager Session Manager or Run Command to operate the instance.
Verify an unauthenticated browser is redirected to Cloudflare Access, then
verify an authorized user can reach Northstar and test Google sign-in. The
seeded Northstar database has no demo login, and Google sign-in creates or links
an identity but does not assign that user to Northstar. Do not expose the origin
or bypass Access to work around a login failure.
