<div align="center">
  <img src="assets/logo.svg" width="64" height="64" alt="Coterie logo" />
  <h1>Coterie</h1>
  <p><strong>Open-source platform for shared digital services.</strong></p>
</div>

<p align="center"><a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a> <a href="https://github.com/cuihairu/coterie/releases"><img alt="Status" src="https://img.shields.io/badge/status-early%20development-orange"></a> <a href="https://github.com/cuihairu/coterie/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/cuihairu/coterie/actions/workflows/ci.yml/badge.svg"></a> <a href="https://cuihairu.github.io/coterie/"><img alt="Docs" src="https://img.shields.io/badge/docs-blue"></a> <img alt="Go" src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white"> <img alt="Docker" src="https://img.shields.io/badge/docker-compose%20ready-2496ED?logo=docker&logoColor=white"></p>

> **English** | [中文](README.zh.md)

Docs: https://cuihairu.github.io/coterie/

---

**Organize subscriptions, seats, members, and shared costs in one place.**

Coterie is designed for any digital service that can be legitimately shared
among multiple people — from streaming and music to software, AI, cloud
services and more.

> **Status: Phase 4 backend complete.** Provider plugin face with
> policy/admission/usage hooks plus a real `claude` plugin sample,
> sandbox payment channel, auto-billing rollover (monthly, yearly, and
> custom day-count cycles), prorated (per-day) split, contribution
> disputes with owner decisions, derived settlement reputation (own
> endpoint plus an owner badge in the marketplace directory),
> append-only audit log, rate limiting on the public auth endpoints,
> sharing-policy usage caps (per member and subscription-wide), seat
> quota enforcement on metered seats, Web Push
> notifications, resource-pool sharing, the Stripe payment channel
> (async adapter with a signed public webhook), the marketplace payment
> gate (admission charged before joining), and abuse controls (platform
> admin role, coterie blocks, abuse reports with an admin inbox) — on
> top of Phase 2's
> usage tracking, quota, marketplace, provider catalog, payment
> adapter, and email/webhook notification channels. Live Stripe
> credentials are all that remains to take real money.
> The full REST API works
> end to end: auth → catalog → subscription → coterie → seats →
> invitations → billing → payments → notifications → usage records →
> marketplace. A React + TypeScript web client covers the daily
> journeys — register/login, the create-circle wizard, seats, billing
> periods and settlements, the join-request inbox with the payment
> gate, usage metering with per-period limits, disputes, the
> marketplace, and notifications — and ships inside the same binary
> (the server serves the SPA on the same port as the API)
> ([design §9](docs/design.md#9-api-design)).

## Quick start

Requires Go 1.26+ and a PostgreSQL 15+ instance (migrations apply
automatically on startup).

```bash
# 1. Configure (see .env.example for all variables)
export DATABASE_URL=postgres://coterie:coterie@localhost:5432/coterie?sslmode=disable
export PORT=8080

# 2. Run
go run ./apps/server
```

Or run the whole stack with Docker Compose (builds the image and starts
PostgreSQL next to it):

```bash
docker compose -f deployments/docker-compose.yml up -d --build
```

The server serves the web client on the same port as the API — open
`http://localhost:8080` for the UI, `/api/v1/...` for endpoints.

Deployment details (configuration, platform admins, upgrades) are covered
in the [docs site](https://cuihairu.github.io/coterie/deployment).

Every route except `GET /healthz`, `POST /api/v1/auth/register`,
`POST /api/v1/auth/login`, the payment-channel webhooks
(`POST /api/v1/payments/webhooks/{method}` and
`POST /api/v1/marketplace/webhooks/{method}` — the channel signature is
their only authentication, so they carry no session), and the public
catalog reads (`GET /api/v1/providers`, `GET /api/v1/products`,
`GET /api/v1/marketplace/coteries`) needs
`Authorization: Bearer <token>` (tokens are issued on register/login and
live for 30 days). Catalog writes additionally require the platform
admin role: the provider/product registry is maintained by the
platform, not by any registered user.

A complete smoke test of the MVP journey (register → provider → product →
subscription → coterie → seats → invite → join → marketplace admission →
billing → settlement → usage → disputes → blocks → reports → notifications)
against a running server:

```bash
scripts/smoke.sh http://localhost:8080
```

`SMOKE_ADMIN_EMAIL` and `SMOKE_ADMIN_PASSWORD` extend the walk to the
platform-admin surface (reports inbox, report decision, audit ledger); the
account must be one the server promoted via `ADMIN_EMAILS`. Back-to-back
runs can trip the auth rate limiter on the third registration — wait a
minute between runs.

## Download

Rolling nightly builds are published on the
[releases page](https://github.com/cuihairu/coterie/releases/tag/nightly);
`SHA256SUMS` covers every asset. Nightly builds are prereleases — not for
production use.

- **Linux tar.gz**: `tar -xzf coterie-nightly-linux-amd64.tar.gz &&
  ./coterie-linux-amd64` — needs a PostgreSQL 15+ instance reachable at
  `DATABASE_URL`, and the repo's `migrations/` directory next to the binary
  (or `MIGRATIONS_DIR` pointed at it); only the deb/rpm packages ship it
- **Linux deb/rpm**: `sudo dpkg -i coterie-nightly-linux-amd64.deb` or
  `sudo rpm -i coterie-nightly-linux-x86_64.rpm` — installs `/usr/bin/coterie`,
  the SQL migrations, and a `coterie.service` unit; set `DATABASE_URL` in
  `/etc/default/coterie`, then `systemctl enable --now coterie`
- **Windows exe**: unzip `coterie-nightly-windows-x86_64.zip` and run
  `coterie.exe` — the archive holds the exe only; copy the repo's
  `migrations/` directory next to it (the server exits without it)
- **Windows MSI**: run `coterie-nightly-windows-x86_64.msi` to install
  coterie.exe under Program Files — the MSI also ships the exe only;
  set `MIGRATIONS_DIR` to a directory holding the repo's `migrations/`

## Testing scope

Keep local checks proportional to the change:

1. **Docs only** (`*.md`, `docs/**`, images) — run the docs build only:
   `npm --prefix docs run build`.
2. **Code changes** — run the affected subset, not the whole suite:
   `go test ./<changed packages>/...` plus the touched vitest files.
3. **Full suite** (`go test ./...` and `npm test`) — only for
   `go.mod` / `go.sum` / `package.json`, `.github/**`, the Docker or
   Compose files, or before a release.

CI mirrors this scope: `.github/workflows/ci.yml` and
`.github/workflows/codeql.yml` both skip docs-only pushes and pull
requests via `paths-ignore` (`*.md`, `docs/**`, `LICENSE`, `*.svg`, and
editor/config files), so test + web + smoke and the security scan run
whenever code, dependencies, or workflows change. The docs-site
workflow (`.github/workflows/docs.yml`) keeps its own inclusion
`paths` filter, publishing the site on `docs/**` changes.

## API overview (v1)

The full endpoint reference lives on the [docs site](https://cuihairu.github.io/coterie/api).

| Area | Endpoints |
|------|-----------|
| Auth | `POST /api/v1/auth/register` · `login` · `logout` · `GET me` |
| Catalog | `/api/v1/providers` · `/api/v1/products` (reads public; writes admin-only; seeded registry ships in migration 0006) |
| Subscription | `/api/v1/subscriptions` (CRUD) · `/api/v1/subscriptions/{id}/seats` |
| Seats | `/api/v1/seats/{id}` · `assign` · `release` |
| Coterie | `/api/v1/coteries` (create with capacity, lifecycle, members, leave) |
| Invitations | `POST /api/v1/coteries/{id}/invitations` · `POST /api/v1/invitations/accept` |
| Billing | `/api/v1/subscriptions/{id}/billing-periods` · `generate` (equal / per_seat / fixed / usage / prorated) · `/api/v1/contributions/{id}` |
| Payments | `POST/GET /api/v1/contributions/{id}/payments` (manual, plus configured channels) · `GET /api/v1/payments/{id}` · `GET /api/v1/payments/methods` · `POST /api/v1/payments/webhooks/{method}` (public, signature-only) |
| Disputes | `POST /api/v1/contributions/{id}/disputes` · `POST /api/v1/disputes/{id}/decide` (owner) · `GET /api/v1/subscriptions/{id}/disputes` |
| Reputation | `GET /api/v1/users/{id}/reputation` (derived settlement stats) |
| Usage | `POST/GET /api/v1/subscriptions/{id}/usage-records` · `GET /api/v1/usage-records/{id}` |
| Marketplace | `GET /api/v1/marketplace/coteries` (public; entries carry a derived owner reputation badge) · `POST/GET /api/v1/coteries/{id}/join-requests` · `POST /api/v1/join-requests/{id}/accept` · `decline` · `DELETE /api/v1/join-requests/{id}` · `POST /api/v1/join-requests/{id}/payments` (payment gate) · `POST /api/v1/marketplace/webhooks/{method}` (public) |
| Notifications | `GET /api/v1/notifications` · `POST /api/v1/notifications/{id}/read` · push endpoints `POST/GET /api/v1/push/subscriptions` · `DELETE /api/v1/push/subscriptions/{id}` · `GET /api/v1/push/vapid-public-key` (key for subscribing) |
| Audit | `GET /api/v1/subscriptions/{id}/audit-logs` · `GET /api/v1/coteries/{id}/audit-logs` (owner, read-only) · `GET /api/v1/admin/audit-logs` (admin, platform-wide) |
| Abuse | `POST /api/v1/coteries/{id}/report` (flag a listed circle) · `GET/POST /api/v1/admin/reports` (admin inbox) · `PUT/DELETE /api/v1/coteries/{id}/blocks/{userID}` (owner blocklist) |

Errors use a single envelope `{"error": {"code", "message", "details?}}`;
lists use `{"items": [...], "meta": {total, limit, offset}}`. Details in the
[design doc](docs/design.md).

## How it works

```text
Provider
    ↓
Subscription
    ↓
Coterie
    ↓
Members
    ↓
Seats / Quota / Cost
```

- **Provider → Product** — any service vendor and its plans, described as plain
  metadata. Generic-first: no hardcoded provider logic in the core.
- **Subscription** — an actual purchase: price, billing cycle, renewal date,
  sharing policy, seat capacity. The single source of cost and capacity.
- **Coterie** — the sharing circle organized around exactly one subscription:
  members, roles, invitations, and cost splitting.
- **Member / Seat** — people are platform users; seats are allocatable units of
  a subscription (quota sharing reuses the same concept).
- **Contribution** — what each member owes per billing period. Phase 1 records
  and settles manually; real payment is an adapter, not the core.

## Design principles

| | |
|---|---|
| Generic first | Netflix is just a provider, never a special case |
| Subscription ≠ Account | Subscriptions, seats, quotas, and credentials are separate concepts |
| Provider agnostic | No `if netflix` in the core — providers are optional adapters |
| Self-hosting first | Single Go binary + PostgreSQL, `docker compose up -d` |
| Payment is an adapter | Phase 1 ships manual settlement only |
| Secrets are optional | No third-party passwords stored by default |

## Documentation

| Document | Description |
|----------|-------------|
| [Project plan](docs/project-plan.md) | Positioning, vision, principles, roadmap |
| [Requirements](docs/requirements.md) | Functional / non-functional requirements, MVP scope and non-goals |
| [Design](docs/design.md) | Domain model, sharing models, billing, architecture, API, deployment |

> Documentation is bilingual: English pages at the repo root, a Chinese mirror under `docs/zh/` (published as `/coterie/zh/`).

## Roadmap

- **Phase 1 — MVP** (complete): users, providers, products, subscriptions, coteries,
  members, seats, contributions, invitations, notifications (manual settlement)
- **Phase 2** (complete): marketplace, provider catalog, payment adapters, email,
  webhooks, usage tracking, quotas
- **Phase 3** (complete): provider/payment/usage plugins, automation (auto-billing
  rollover), advanced billing (prorated split), disputes, reputation
- **Phase 4** (complete): audit log, owner reputation badge in the marketplace,
  rate limiting, custom billing cycles, per-member usage limits,
  resource sharing mode, the marketplace payment gate (D25), and abuse
  controls — platform admin, reports, and coterie blocks (D26)
- **Remaining**: the Stripe payment channel (D24) — waits on external
  credentials (Web Push is fully wired: channel, subscriptions, and the
  VAPID public-key endpoint; keys come from `cmd/vapidkeygen`)
- **Web client** (in progress): React + TypeScript SPA embedded in the
  Go binary — auth and session lifecycle, the create-circle wizard,
  seats (assign, release, relabel, disable, quota/resource metering),
  billing write actions with all five split modes (D9), the
  join-request inbox with the payment gate, the owner blocklist, usage
  metering, disputes, the marketplace directory with the owner's
  listing toggle and request history, invitation history, subscription
  settings, the admin inbox with the platform audit ledger, and the
  browser push toggle with registered-endpoint management on the
  notifications page

## Tech stack

Go (stdlib `net/http`, GORM) · PostgreSQL (hand-written SQL migrations,
applied by golang-migrate on startup) · React + TypeScript (Vite, Tailwind
CSS, TanStack Query / Router) — see the [design
doc](docs/design.md) for details.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Please also read our
[Code of Conduct](CODE_OF_CONDUCT.md).

## Security

See [SECURITY.md](SECURITY.md).

## License

[Apache License 2.0](LICENSE)
