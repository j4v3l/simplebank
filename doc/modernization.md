# SimpleBank modernization audit

Branch `dev` began at `origin/master` (`97f000f`). The Nuxt replacement was checked on 29 December 2026. See [local startup](../README.md#start-locally) and the [frontend guide](../frontend/README.md).

## Findings and changes

| Area | Starting point | Changes on dev |
| --- | --- | --- |
| Toolchain | Go 1.24 in the module and 1.22 in the builder and CI | Go 1.27.5, generated protobuf and sqlc bindings, updated dependency lockfiles and CI checks |
| Web client | Standalone Vue sign-in and profile client with browser-managed credentials | Nuxt 4.7.1, Vue 3.5.48, Node 26, shared layouts and a same-origin server API |
| Startup | Separate frontend and a port wait script | Compose health checks, versioned migrations, non-root application containers, hot reload, Mailpit and private Ollama |
| Gateway | Four user RPCs. The separate Gin router in the course code was inactive. | Preserve the RPCs. Mount browser session, ledger and assistant handlers on the active HTTP gateway in `main.go`. |
| Identity | Mail credentials in the original config, links in HTTP logs, stale verification after changing email | Runtime configuration, random single-use links, local inbox, query strings omitted from logs, email and password invalidation triggers |
| Ledger | Existing accounts had no declared unit. The development database contained one login and no accounts, transfers or entries. | Preserve logins and legacy amounts. Use integer cents on new USD, EUR, GBP and CAD wallets. Isolate personal accounts from the shared demo. |
| Assets | Tracked executable and duplicate Swagger assets | Embed Swagger UI from `doc/swagger` in the Go binary. Package local fonts, icons and original SVG illustrations with Nuxt. |

## Screen coverage

The [reference project](https://www.behance.net/gallery/234937291/AI-Finance-Management-SaaS-UX-UI-DashboardDesign/modules/1349522291) supplies the dashboard, assistant and transactions layouts. The [wallet](https://mir-s3-cdn-cf.behance.net/project_modules/1400_webp/c31140234937291.68ccf8c9a9db0.png), [landing](https://mir-s3-cdn-cf.behance.net/project_modules/1400_webp/ce9aff234937291.68ccf8c9aaa74.png) and [mobile](https://mir-s3-cdn-cf.behance.net/project_modules/1400_webp/48d356234937291.68ccf8c9a8f49.png) boards informed the other layouts. SimpleBank keeps its own name and uses the reference palette, spacing and type families. Screens without detailed examples use the same components. The sidebar promotes a functional banking action in place of a paid subscription.

| Screen | Nuxt route | Implemented behavior |
| --- | --- | --- |
| Landing | `/` | Product illustration, feature overview, sign-in, registration and shared demo |
| Authentication | `/register`, `/login`, `/verify` | Empty personal wallet, sign-in, local email verification, session renewal and logout |
| Dashboard | `/dashboard` | Balance, deposits, transfers, comparative cash flow, score, activity, spending, assistant and exchange |
| Assistant | `/assistant` | Local conversation, prompt cards, verified totals, linked transactions, export, new chat and retry |
| Transactions | `/transactions` | Cards, transfers, payment requests, wallet and date filters, sorting, selection and CSV |
| Wallet | `/wallet` | Multi-currency balances, cards, limits, top-ups, payments and exchange confirmation |
| Invoices | `/invoices` | Incoming and outgoing requests and invoices, due dates, pending and paid status, settlement |
| Reports | `/reports` | Wallet-specific cash flow, income and expense breakdowns, date and category filters, export |
| Settings | `/settings` | Profile, resend verification, password changes and default wallet |
| Help | `/help` | Searchable instructions for local banking and model behavior |

## API and data

Nuxt forwards `/api/` to `/v1/`. The Go handlers live in [webapp](../webapp/) and [bank](../bank/). The Swagger page documents the original protobuf gateway. The following additional routes use JSON.

| Method | Gateway routes | Behavior |
| --- | --- | --- |
| POST | `/v1/auth/register`, `login`, `demo` | Return the public profile and set a server-only session header that Nuxt exchanges for an HTTP-only cookie. Demo requires development mode. |
| GET | `/v1/me`, `/v1/bank` | Current profile or a consistent snapshot of the signed-in user's wallets, cards, entries, invoices and rates |
| POST | `/v1/auth/update`, `resend`, `verify`, `logout` | Profile, verification and session lifecycle |
| POST | `/v1/bank/account`, `deposit`, `transfer`, `card`, `card/update`, `payment`, `invoice`, `pay`, `exchange` | Financial writes require a UUID in `Idempotency-Key`. A matching retry returns the original receipt. |
| POST | `/v1/bank/quote`, `/v1/bank/rates` | Quote an exchange between owned wallets or retry the published feed |
| POST | `/v1/assistant` | Authenticate, calculate wallet aggregates and send a limited conversation to the local model |

- Migrations 6 and 7 add the banking schema and web sessions. Older wallets marked `in_cents=false` require reconciliation before use. Migrations leave their values unchanged.
- The database serializes concurrent card spending and invoice settlement. Transfers lock accounts in a consistent order. A failed posting rolls back its receipt, balances, entries and invoice changes together.
- Reporting uses UTC dates, signed entries and one currency at a time. Exchange legs affect balances and stay outside income and spending. The score requires three active months and positive income over the last twelve calendar months. It is 50 plus net cash flow as a percentage of income, rounded and limited to 0–100. It has no credit-rating function.
- Frankfurter receives only currency codes. The Go service refreshes hourly and retries after five minutes on failure. It stores the publication date and source. The backend rounds once to destination cents and rejects a changed quote until reconfirmed.
- PostgreSQL stores a digest of the web session identifier. Password changes invalidate earlier sessions. Assistant chat stays in browser memory. Ollama receives the question, limited chat history and summary for the selected wallet. It has no banking tools. Answers may be inaccurate, so computed figures and linked activity stay visible.

## Verification

- Started a clean copy with an empty test database and no host dependency folders. Confirmed both directions of Nuxt hot reload preserved form input. A restart preserved all four demo balances and 89 demo entries without another seed.
- Checked the original local login and ran registration, Mailpit verification, settings changes, logout and route guards in Chromium. Reviewed desktop and phone layouts for all ten areas.
- Deposited $100 and transferred $12.50 between test users. Both balances, the filtered CSV and report agreed. Tested card limits, freezing, requests, invoices and an exchange. Go tests cover ownership, concurrent transfers, retries, duplicate settlement and separation of demo users.
- Checked live Frankfurter rates and a live Ollama response. Stopping Ollama left banking and totals available. Retry worked after restart. Tests with controlled feeds cover first start offline, incomplete updates, cache use, rounding and quote changes.
- Passed `make test`, Go race tests against a dedicated database, `go vet`, module verification, tidy checks, `govulncheck`, actionlint, Nuxt type checks, lint, Vitest, production build and npm audit. The dependency scans reported no known vulnerabilities.

## Frontend polish

- A Vite config plugin translates the legacy CSS source-map flag emitted by Nuxt 4.7 for both builds. It keeps explicit settings intact and stops applying once Nuxt omits the old flag.
- The shared bank dropdown uses Reka UI for keyboard interaction, typeahead and focus management. The date picker supports month and year navigation, bounded dates, Today and Clear. Both menus stay inside the active modal when required.
- Chromium checks exercise keyboard and touch controls, selecting and clearing filters, currency and period changes, disabled exchange pairs, and repeated opening and dismissal of transfer dialogs.

## Operating limits

- Development data and Mailpit are shared on this machine. Use test data. The bank snapshot currently reads the entire account history, and Nuxt paginates in memory. Large histories will need server-side pagination and aggregation.
- TypeScript remains on 6.0.3 for compatibility with the lint toolchain. The scoped npm overrides are listed in the frontend guide.
- Rotate the old tracked email credential if it was valid. It may remain in Git history or older images. No external mail was sent, and no production deployment or live database upgrade was performed.
