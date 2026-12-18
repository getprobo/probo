# @probo/sign demo

A minimal but realistic Express + React app that shows how to integrate
`@probo/sign` into your product's signup flow.

## What it demonstrates

| Step | Where | API |
|------|-------|-----|
| 1. Mint identity JWT | `src/server.ts` → `POST /token` | `signIdentity(orgSecret, { sub, email, name })` |
| 2. Create the browser client | `src/client/app.tsx` | `new ProboDocuments({ baseUrl, publishableKey, identityToken })` |
| 3. Load document content | `src/client/app.tsx` | `probo.loadDocument(signingConfigId)` |
| 4. Render consent checkbox | `src/client/app.tsx` | `doc.consentText`, `doc.pdfUrl` |
| 5. Record acceptance | `src/client/app.tsx` | `probo.accept([signingConfigId])` |
| 6. Verify acceptance status | `src/client/app.tsx` | `probo.status([signingConfigId])` |

The proxy in `src/server.ts` forwards `/api/sign/v1/*` to the Probo backend
and injects `X-Forwarded-For` so the data plane can record the client IP
(the browser SDK does not send `ip_address` in the request body).

## Prerequisites

```
node >= 22
npm  >= 11
```

Install from the monorepo root (this also symlinks `@probo/sign` from source):

```bash
# From the repo root
npm install
```

## Configuration

| Env var | Default | Description |
|---------|---------|-------------|
| `PROBO_SECRET_KEY` | `sk_test_replace_with_your_secret_key` | Organization secret key — shown once at rotation in the Probo console. Used to sign identity JWTs and to authenticate server→data-plane calls. |
| `PROBO_API_URL` | `https://app.probo.com` | Base URL of the Probo backend. Change to a local or staging URL during development. |
| `PORT` | `3000` | Local port for the demo server. |

Also replace `SIGNING_CONFIG_ID` in `src/client/app.tsx` with your publishable
key (`pk_live_...` or `pk_test_...`) from:
**Console → Document → Signing config → Publishable key**

## Run

```bash
# From the repo root
PROBO_SECRET_KEY=sk_test_xxx \
PROBO_API_URL=http://localhost:8080 \
npm run dev -w @probo/sign-demo
```

Or from this directory:

```bash
PROBO_SECRET_KEY=sk_test_xxx \
PROBO_API_URL=http://localhost:8080 \
npm run dev
```

Then open **http://localhost:3000** in your browser.

## Flow

1. **Account details** — fill in name, email, and password, then click
   _Continue to terms_.
2. **Terms acceptance** — the server mints an identity JWT; the browser loads
   the current document and shows the consent checkbox.  Checking the box
   records the acceptance via `probo.accept()`.
3. **Confirmation** — `probo.status()` verifies the acceptance is recorded;
   the _Create account_ button activates once status is `ACCEPTED`.
4. **Welcome screen** — account created.

## Adapting to your product

- Replace `POST /token` with your actual auth-gated endpoint that reads the
  user from the session (not from the request body as the demo does).
- Replace `SIGNING_CONFIG_ID` with your real publishable key.
- Replace `PROBO_SECRET_KEY` with your organization secret key (never commit it).
- For server-side acceptance (no browser SDK), call
  `POST /api/sign/v1/documents/{signingConfigId}/acceptances` directly from
  your backend with the secret key — no identity JWT required.
- Activate the signing config in the Probo console before going live
  (DRAFT → ACTIVE); the demo will show a `config_not_active` error otherwise.
