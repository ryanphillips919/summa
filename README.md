# Summa

## CI and deployment

Linux is Summa's primary testing environment and planned deployment platform.

GitHub Actions runs automated formatting, testing, and build checks on Ubuntu. GitLab CI is configured to run equivalent checks in a Debian-based Go container using our self-hosted Docker runner.

Developers using Windows can work through WSL or Docker.

## Ledger rules

All code that handles money must follow [docs/ledger-rules.md](docs/ledger-rules.md) (double-entry, append-only, derived balances).

## Team
- David Kendall
- Ryan Phillips
- Graham Taggart
- Sawyer Evans

## Status
CS 4000 Capstone project, Fall 2026.

## Installation for dependencies 
```sh
# use this on to install templ onto your path
go install github.com/a-h/templ/cmd/templ@latest
# or install locally to the project if you don't want templ on your path
go get -tool github.com/a-h/templ/cmd/templ@latest 
# for the actual dependencies that aren't the standard lib
go get -u github.com/starfederation/datastar-go modernc.org/sqlite github.com/go-chi/chi/v5 github.com/nats-io/nats.go@latest github.com/nats-io/nats-server/v2@latest
# sqlc and goose
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install github.com/pressly/goose/v3/cmd/goose@latest
```


## Generating and running the code
For the templ code.
```sh
go tool templ generate # whenever you change a templ file you need to run this to apply the changes. templ is compiled into Go code so without it the pages won't update
# otherwise for local development you can use this to watch all the changes and apply in real-time
go tool templ generate --watch --proxy="http://localhost:8080" --cmd="go run ."
```

For the sqlc and goose migrations
```sh
sqlc generate # this generates the sql into Golang code. Whenever you update your SQL commands/queries run sqlc generate.
```

Goose is for our database migrations, and creating the tables.
Whenenver you need to alter a table/create a new table you'll need to run the below command. Always add the -s flag because it
generates the sql file as 00000_some_database_manipulation.sql, and goose migrates the database in lexicographical order.
```sh
goose -s create some_database_manipulation sql
# to run migrations themselves
goose up
# when you need to downgrade
goose down
```

For the server itself, configure OIDC as described below, then run:
```sh
go run . # basically says run this code at the root directory, so with chi it will start up the server and print the localhost to open the server and see
```

### OIDC configuration

Startup requires OIDC settings. For local development, set these environment
variables or put them in a `.env` file in the project root (the file is ignored
by Git):

```dotenv
OIDC_ISSUER=https://your-identity-provider.example
OIDC_CLIENT_ID=your-client-id
OIDC_CLIENT_SECRET=your-client-secret
OIDC_REDIRECT_URL=http://localhost:8080/auth/callback
```

Use the issuer and credentials from your identity provider, and register the
exact redirect URL with it. Do not commit real credentials. When
`OIDC_CLIENT_SECRET` is set, all four settings must be supplied locally.

Otherwise, Summa reads the JSON object at `/summa/oidc/settings` from AWS
Systems Manager Parameter Store, using the selected AWS profile or instance
role. Set `AWS_REGION` to the region containing the parameter, or configure
`region` in that profile. The identity needs permission to read and decrypt
the parameter. For an AWS IAM Identity Center (SSO) profile, also configure
its `sso_region` (which can differ from the Parameter Store region) and sign in
with `aws sso login --profile your-profile`; select it with `AWS_PROFILE`.
If credential refresh reports a missing region, check the profile's SSO
configuration as well as the Parameter Store region.

In the CI/CD pipeline there will be some commands that Go comes built in that are really useful for formatting, linting, testing etc.
```sh
go fmt ./.. # format your golang code in all directories
go test . # test all the test files. It's nice because we can have a single test.go file and Go knows how to run the tests, and will exclude them in the build
go build . # build this into a Golang binary for deployment/this is what Docker will build for us for the VM.
```


## Analytics starter

For local `go run .`, install the Python requirements into a project virtual environment:

```sh
python3 -m venv .venv
.venv/bin/python -m pip install -r analytics/requirements.txt
go run .
```

The Go client uses this `.venv` by default; `SUMMA_ANALYTICS_PYTHON` overrides it.

The analytics API currently selects organization ID 1. For the analytics page,
it invokes `analytics/engine.py` with the SQLite path, organization ID, and
forecast settings; Python loads that organization's cash movements directly
from SQLite and returns the dashboard JSON. The Go client stops the subprocess
after 10 seconds.

The engine supports 1-90 day forecasts. With at least 90 days of history it
uses Holt-Winters with an approximately monthly 30-day seasonal cycle; a 7-day
rolling mean remains the limited-history fallback. It reports rolling-origin
MAE for both models. Expense outliers are compared within their ledger category,
and exact duplicate candidates are grouped by date, amount, and category.
These are review signals, not accounting advice.

Use Apache ECharts for the first dashboard: plot observed daily cash flow, the
selected forecast, a confidence band, and a linked anomaly-review table. D3 is
better reserved for a bespoke ledger-flow or relationship visualization.

Run the integration test with `go test ./...`. The container includes Python 3.
Set `SUMMA_ANALYTICS_PYTHON` or `SUMMA_ANALYTICS_SCRIPT` when non-default paths
are required.

The `data/` directory contains local runtime state, including SQLite databases and NATS files. It must not be committed.

### Northstar demo database

From the repository root, start the app with:

```sh
go run .
```

When `SUMMA_DB` is unset, the app uses `data/northstar-demo.db`. On the first
run, if that path does not exist, it creates a separate Northstar database with
six months of fictional activity. Later runs reuse it, so changes made during a
demo persist. An existing path is never seeded or replaced; if it contains an
empty or different database, the app will use that database as-is (with pending
schema migrations applied).

Set `SUMMA_DB` to use a different database, for example
`SUMMA_DB=data/summa.db go run .` to open the previous default. Explicitly
configured databases are not automatically seeded. To create a separate fresh
demo at a new path, use:

```sh
go run ./cmd/northstar --as-of 2026-12-09 data/another-demo.db
SUMMA_DB=data/another-demo.db go run .
```

The setup command refuses any existing path. Omitting `--as-of` uses today's
date; a fixed date produces the same dataset. The current month is partial.
Database files are ignored by Git.

The dataset has 12 customers, 24 invoices (including two drafts), balanced
journal transactions and cash activity for analytics. Ledger payments are not
allocated to individual invoices, so an invoice's payment or overdue status
cannot be inferred. The dashboard shows ledger account balances, month-to-date
income, cash movements, and recent journal entries. It identifies cash,
receivables and payables using the exact account names `Cash`, `Accounts
Receivable`, and `Accounts Payable`, respectively; unconfigured accounts show
as unavailable. Income is revenue less expenses. Analytics requires the Python
dependencies listed in `analytics/requirements.txt`; set
`SUMMA_ANALYTICS_PYTHON` if they are installed in a non-default environment.

Startup still requires the OIDC configuration above and access to its discovery
endpoint. **Authentication is not yet connected to organization selection or
route protection:** the dashboard, invoices, journal, and analytics currently
read organization ID 1, even when no one is signed in. Google sign-in creates a
new organization for a new Google user (or links an existing email); it does not
join Northstar automatically. The seeded database has no demo login. Use this
setup only in a trusted local demo environment; signing in does not scope these
routes to the signed-in user's organization. The embedded NATS store also uses
`data/js` independently of `SUMMA_DB`.
