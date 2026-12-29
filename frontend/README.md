# SimpleBank frontend

## Run the application

Run `docker compose up --build` from the [repository root](../README.md).
Open [SimpleBank](http://localhost:3000/) and choose **Try demo** to explore
the shared account, or **Sign up** to start with an empty wallet.
All funds are simulated. Local verification mail appears in
[Mailpit](http://localhost:8025/).

Compose runs Nuxt in development mode. Edit a file under `app/` and the browser
updates automatically. Rebuild the image after changing package dependencies.

## Check the frontend

To run these checks outside Docker, use Node.js 26 and run these commands in
`frontend/`.

```sh
npm ci
npm run lint
npm run typecheck
npm run test:unit -- --run
npm run build
npm audit
```

To work on the UI separately with a running Go gateway, use
`npm run dev -- --port 3001`. Nuxt uses `http://localhost:8080` by default.
Set `NUXT_API_PROXY_TARGET` to the gateway origin if it runs elsewhere.
Do not include `/v1` in the origin.

## Code map

- `app/pages/` contains each route. The default layout supplies the navigation,
  search dialog and shared banking actions. Public pages use a separate layout.
- `app/composables/useBank.ts` owns the current profile, selected currency,
  account data and requests. The browser calls the same-origin `/api/` routes.
- `server/api/` forwards those requests to the Go gateway under `/v1/`.
  The session cookie is HTTP-only. Account data and assistant responses stay
  in memory until sign-out or reload.
- `app/components/` holds the common dialogs, charts, tables and assistant.
  Display amounts start as integer cents. Report dates use UTC.
- `app/components/BankSelect.vue` styles Reka UI listboxes and keeps wallet
  IDs, filter values and time periods in their original data types.
  `BankDate.vue` applies UTC date limits in forms and activity filters.
- `app/utils/cashflow.ts` builds the dashboard totals and score.
  The Go assistant calculates its own totals from the signed-in user’s records.
  Keep the two formulas aligned when changing either implementation.
- `tests/` covers money display and parsing, period boundaries, summaries
  the finance score and calendar keyboard navigation.

The scoped dependency overrides in `package.json` select patched versions
of `minimatch` and `tar` for two transitive dependencies. Recheck the parent
packages and run the checks above when updating Nuxt.
