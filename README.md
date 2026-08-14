# Gulder.kz

Online flower shop: a Go API and a Next.js storefront, bilingual in Russian and
Kazakh.

```
backend/    Go 1.26 · Chi · pgx · sqlc · PostgreSQL 17
frontend/   Next.js 16 (App Router) · TypeScript · Tailwind v4 · next-intl
```

---

## Running the whole stack

```sh
cp .env.example .env
# Set JWT_SECRET — minimum 32 characters:
#   node -e "console.log(require('crypto').randomBytes(48).toString('base64'))"

docker compose up --build
```

Compose reads the **repository root** `.env`, not `backend/.env`. The two are
separate: compose passes its values into the containers, while `backend/.env`
configures the API when you run it directly on the host. You only need the
second one for local development outside Docker.

| Service      | URL                              |
| ------------ | -------------------------------- |
| Storefront   | http://localhost:3000            |
| API          | http://localhost:8080            |
| API docs     | http://localhost:8080/swagger/   |
| Health       | http://localhost:8080/health     |
| PostgreSQL   | localhost:5433                   |

Migrations run automatically as a one-shot service that the API waits for, so
the schema is always current before the first request is served.

### Creating the first administrator

There is no default admin password — one would be a permanently open door
somebody forgets to close. Create the account explicitly:

```sh
docker compose run --rm --entrypoint /app/seed \
  -e ADMIN_EMAIL=you@example.kz \
  -e ADMIN_PASSWORD='a-long-password' \
  api -demo
```

`--entrypoint` is required, not optional: the image's entrypoint is the API
binary, and trailing arguments are appended to it rather than replacing it —
`... api /app/seed` would silently start a second API server instead of
seeding. Drop `-demo` to create only the administrator, without the demo
catalog.

The password must be at least 12 characters. There is no default: a known
default admin password is a permanently open door that somebody forgets to
close.

---

## Backend

### Local development

`make` is not installed on Windows by default. Both forms are given below.

| Task                | make               | direct                                            |
| ------------------- | ------------------ | ------------------------------------------------- |
| Run the API         | `make dev`         | `go run ./cmd/api`                                |
| Build               | `make build`       | `go build -o bin/api ./cmd/api`                   |
| Test                | `make test`        | `go test -race ./...`                             |
| Format + vet + test | `make check`       | `go fmt ./... && go vet ./... && go test ./...`   |
| Apply migrations    | `make migrate-up`  | `go run ./cmd/migrate up`                         |
| Roll one back       | `make migrate-down`| `go run ./cmd/migrate down 1`                     |
| Schema version      | `make migrate-status` | `go run ./cmd/migrate version`                 |
| New migration       | `make migrate-create NAME=add_widgets` | `go run ./cmd/migrate create add_widgets` |
| Regenerate SQL code | `make sqlc`        | `docker run --rm -v "$PWD:/src" -w /src sqlc/sqlc:1.31.1 generate` |
| OpenAPI spec        | `make docs`        | see the Makefile                                  |

The migration runner reads `DATABASE_URL` from the environment or from
`backend/.env`, so no connection string is repeated on the command line.

> **Windows: "An Application Control policy has blocked this file."**
> `go run` compiles to a temporary executable under `AppData\Local\go-build`
> and runs it from there, which some Application Control policies forbid.
> Either build to a path inside the project and run that
> (`go build -o bin/seed.exe ./cmd/seed` then `.\bin\seed.exe`), or run the
> command in its container as shown above — the images already contain both
> the `seed` and `api` binaries.

**Migrations run through `cmd/migrate`, not the golang-migrate CLI.** That CLI
registers its database drivers behind build tags; installed as a Go tool
dependency it builds without any of them and fails at runtime with
`unknown driver postgres`, and build tags cannot be passed through `go tool`.
The runner here imports the pgx driver directly — keeping pgx as the module's
only PostgreSQL driver — and embeds the migration files with `go:embed`, so
there is no path or working directory to get wrong.

A failed migration leaves the schema marked dirty and blocks every later run.
`go run ./cmd/migrate version` says so explicitly and prints the exact command
to recover.

**sqlc runs from its Docker image rather than as a Go tool dependency.**
`go get -tool sqlc` pulls in a ClickHouse parser this project has no use for,
and that dependency does not resolve reliably from the module proxy. The image
needs no Go toolchain at all, which also makes it simpler in CI. The version is
pinned in the Makefile and in the CI workflow.

### Architecture

Feature-based. Each feature under `internal/` owns its own handler, service,
repository interface, DTOs, routes and `queries.sql`:

```
internal/
  auth/ category/ product/ cart/ order/ review/ banner/ upload/ settings/
  telegram/          Telegram Bot API adapter
  notification/      the seam features talk to, so no feature imports telegram
  api/               route assembly — the only file that knows the full map
  common/
    config/ logger/ response/ errors/ database/ middleware/
    auth/ validator/ pagination/ storage/ locale/ httpx/
```

Notable decisions:

- **No ORM.** SQL is hand-written in each feature's `queries.sql`; sqlc
  generates typed Go from it against the real migrations, so generated code
  cannot drift from the shipped schema.
- **Money is whole tenge in `bigint`.** KZT has no subunit in retail use, so
  integers stay exact and avoid decimal marshalling entirely.
- **Bilingual content is suffixed columns** (`name_ru` / `name_kk`) rather than
  a translations table: every read stays a single-row fetch with no joins. A
  third locale would justify revisiting that.
- **Admin routes are guarded at the subtree**, not per handler, so a new admin
  endpoint is protected by default.
- **Access tokens are read only from the `Authorization` header**, never from a
  cookie. The browser therefore never attaches them automatically, which
  removes CSRF from the whole authenticated API. The refresh token does live in
  an httpOnly cookie and is rotated on every use.
- **No Redis.** Rate limiting is an in-process sliding window, which is right
  for a single instance. Running several replicas is the point at which a
  shared counter starts to earn its keep.

### Configuration

Every variable is documented in `backend/.env.example`. `JWT_SECRET` and
`DATABASE_URL` are required; startup fails loudly with a list of every problem
rather than one at a time.

Telegram notifications turn on only when both `TELEGRAM_BOT_TOKEN` and
`TELEGRAM_CHAT_IDS` are set. Otherwise the channel is simply absent, so local
development needs no bot. Orders whose notification fails are retried by a
background sweep every 15 minutes.

---

## Frontend

```sh
cd frontend
pnpm install
pnpm dev          # http://localhost:3000
pnpm build
pnpm typecheck
pnpm lint
```

The API URL is read from `NEXT_PUBLIC_API_URL`. Next inlines `NEXT_PUBLIC_*`
into the client bundle at build time, so it is a build argument in Docker
rather than a runtime variable.

### Architecture

Feature-Sliced Design:

```
src/
  app/[locale]/     routing only — every page is a thin server component
  widgets/          composed page sections (header, footer)
  features/         user-facing interactions (catalog filters, checkout form)
  entities/         domain objects and their hooks (product, cart)
  shared/           api client, ui kit, lib, providers
  i18n/             routing, request config, message catalogs
```

### Admin panel

`/admin` — dashboard, orders, products, categories, reviews, banners and site
settings. Sign in with the administrator created by the seed step.

It sits **outside** the `[locale]` segment and is excluded from the i18n proxy,
so it has its own root layout and a single language. Staff do not need two
translations of an internal tool, and `/admin` and `/kk/admin` would otherwise
be the same Russian interface at two URLs.

Authentication is client-side and deliberately minimal:

- the access token is held in memory, never in localStorage — a token in
  storage is readable by any injected script, whereas the long-lived refresh
  token lives in an httpOnly cookie the browser will not hand to JavaScript
- reopening the tab silently exchanges that cookie for a new access token, so
  a reload does not ask for a password
- a 401 mid-session transparently refreshes and replays the request, so a
  half-filled product form is never lost to an expired token; concurrent
  requests share one refresh, because refresh tokens rotate on use and racing
  refreshes would sign the admin out

The guard in the browser is a convenience, not the security boundary: every
`/admin/*` endpoint verifies the token and the admin role server-side.

### Building behind a TLS-inspecting proxy

Some corporate networks and antivirus products re-sign HTTPS with a private
root CA. The host trusts it; a container does not, so registry and font
downloads inside `docker compose build` fail with
`SELF_SIGNED_CERT_IN_CHAIN`. Two build arguments handle it, both defaulting to
the secure behaviour so CI is unaffected:

```sh
# Preferred — verification stays on:
docker compose build --build-arg NPM_CA_CERT="$(cat corp-ca.pem)" web

# Last resort, on a network you trust:
NPM_STRICT_SSL=false docker compose build web
```

Export the CA from the Windows store with:

```powershell
Get-ChildItem Cert:\LocalMachine\Root |
  Where-Object { $_.Subject -match 'Kaspersky|ESET|Zscaler|Netskope|Fortinet' } |
  ForEach-Object {
    "-----BEGIN CERTIFICATE-----"
    [Convert]::ToBase64String($_.RawData, 'InsertLineBreaks')
    "-----END CERTIFICATE-----"
  } | Out-File -Encoding ascii corp-ca.pem
```

If neither works, run the frontend on the host (`pnpm dev`) against the
Dockerised API — the host already trusts the CA.

### Internationalisation

Russian is the default and lives on unprefixed paths (`/catalog`); Kazakh is
prefixed and uses translated pathnames (`/kk/katalog`). Both are declared in
`src/i18n/routing.ts`, and link targets are typed against that list — a
mistyped href is a build error, not a 404 found later.

Note for Next.js 16: `middleware.ts` is now `proxy.ts` and its export is named
`proxy`. The edge runtime is not available there.

---

## Deployment

`.github/workflows/ci-cd.yml` runs three stages on every push to `main`:

1. **test** — lint, generated-code drift, backend tests against a real
   PostgreSQL, migration rollback check, frontend lint and typecheck
2. **build** — both Docker images, pushed to GHCR tagged `latest` and the
   commit SHA
3. **deploy** — pulls those images on the server over SSH, restarts the stack,
   waits for `/health` to answer

Pull requests run stages 1 and 2 only, and stage 2 builds without pushing: a
PR from a fork must not be able to publish an image under this repository.

### What the target host needs

Docker, plus a directory containing a `.env`. No source checkout: migrations
run from a binary inside the API image with the SQL embedded, and CI copies
`docker-compose.prod.yml` across on every deploy.

```sh
# on the server, once
mkdir -p /srv/gulder && cd /srv/gulder
cat > .env <<'EOF'
POSTGRES_USER=gulder
POSTGRES_PASSWORD=<strong password>
POSTGRES_DB=gulder
JWT_SECRET=<48 random bytes, base64>
APP_BASE_URL=https://gulder.kz
CORS_ALLOWED_ORIGINS=https://gulder.kz
TELEGRAM_BOT_TOKEN=
TELEGRAM_CHAT_IDS=
EOF
chmod 600 .env
```

**Production secrets live only on the server.** CI never receives the database
password or the JWT secret — it can deploy the application without being able
to read what the application protects.

Both services bind to `127.0.0.1`, so a reverse proxy (Caddy, nginx) terminates
TLS and forwards `/` to `:3000` and `/api` to `:8080`. PostgreSQL publishes no
host port at all.

### Repository configuration

Secrets (Settings → Secrets and variables → Actions → Secrets):

| Secret | Purpose |
| --- | --- |
| `DEPLOY_HOST` | server address |
| `DEPLOY_USER` | SSH user, a member of the `docker` group |
| `DEPLOY_SSH_KEY` | private key, whose public half is in the user's `authorized_keys` |
| `DEPLOY_KNOWN_HOSTS` | output of `ssh-keyscan <host>` |

`DEPLOY_KNOWN_HOSTS` is not optional. Pinning the host key is what stops a
deploy from handing its credentials to whatever answers on that address;
`StrictHostKeyChecking=no` would do exactly that.

Variables (same page → Variables):

| Variable | Example |
| --- | --- |
| `DEPLOY_PATH` | `/srv/gulder` |
| `DEPLOY_PORT` | `22` (optional) |
| `NEXT_PUBLIC_API_URL` | `https://gulder.kz/api/v1` |
| `NEXT_PUBLIC_SITE_URL` | `https://gulder.kz` |

The two `NEXT_PUBLIC_*` values are **build** inputs, not runtime ones: Next
inlines them into the client bundle, so changing them requires a rebuild.

### Rollback

Every deploy tags its images with the commit SHA, so rolling back names an
exact build rather than "whatever `latest` was an hour ago":

```sh
ssh user@host
cd /srv/gulder
IMAGE_API=ghcr.io/<owner>/<repo>/api:<previous-sha> \
IMAGE_WEB=ghcr.io/<owner>/<repo>/web:<previous-sha> \
  docker compose -f docker-compose.prod.yml up -d
```

Note that this rolls back code, not the schema. A migration that has already
run stays applied — write migrations so the previous release can still run
against the new schema, or roll the schema back deliberately with
`docker compose -f docker-compose.prod.yml run --rm --entrypoint /app/migrate api down 1`.

### Known limitation

`docker compose up -d` recreates containers, so there are a few seconds of
downtime per deploy. For a shop taking phone orders that is not worth the
complexity of blue-green; if it becomes one, the fix is two web containers
behind the reverse proxy, swapped after the health check passes.

## Tests and CI

```sh
cd backend && go test -race ./...
```

Backend tests cover the security-critical and pure logic: JWT round trips and
the alg-confusion and foreign-signature rejections, password hashing, delivery
date and lead-time rules, delivery pricing, request validation and body
binding, storage path traversal, and Telegram message escaping.

The **migration rollback check** in CI is worth calling out: every migration is
rolled all the way back and re-applied, because a `down` file that does not
work is otherwise discovered during an incident. So is the codegen check — it
regenerates the sqlc output and fails if it differs from what is committed,
which catches a query edited without regenerating.
