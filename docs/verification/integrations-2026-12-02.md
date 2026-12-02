# Integrations verification — 2026-12-02

All generated applications live outside the repository. The starter templates were
copied, built and exercised; no generated app is a product-tree artifact.

## OAuth social login

- Template tests: `cargo test --test social` in `templates/base` — **2 passed**. The
  second test pre-registers an unverified account with a chosen password, links a
  verified provider email, and confirms the old password and remember token no
  longer work. An adversarial review confirmed the pre-hijack fix; password rotation
  invalidates the old session fingerprint and clearing the remember token drops old
  remember cookies.
- The test uses `laravel::auth::social::fake()` with a verified GitHub profile,
  asserts the redirect to the fake provider, the callback redirect to
  `/dashboard`, the authenticated session, the created `social_identities` row and
  the email verification flag.
- Real provider credentials were not available. The callback code follows the
  framework's provider API; configure `GITHUB_CLIENT_ID`/`GITHUB_CLIENT_SECRET`
  (or Google/Microsoft) and set `STARTER_SOCIAL_LOGIN=true`.
- UI probe: `STARTER_SOCIAL_LOGIN=true npx playwright test tests/e2e/social-ui.spec.ts`
  — **1 passed (1.2 s)**; the three provider links target `/auth/{provider}`.
- Migration: `0002_01_01_000042_create_social_identities.rs`.

## Email one-time-code 2FA

- Generated admin app at `/tmp/otp-app`, SQLite, latest template.
- Command: `STARTER_EMAIL_OTP=true npx playwright test tests/e2e/otp.spec.ts --project=desktop`
  — **1 passed (4.4 s)** on the first probe and **1 passed (6.7 s)** on the final template build.
- The browser submitted a wrong code, saw the validation error, read the six-digit
  code from the captured test mailbox, submitted it and reached `/dashboard`.
- Migration: `0002_01_01_000043_create_two_factor_codes.rs`. The final template also passed
access/account Playwright regressions (4/4) and the template Rust suite (10/10). Codes are bcrypt
  hashes, expire after ten minutes, are single-use, and verification is limited to
  six attempts per minute per user. Social logins take the same second-factor path.

## S3-compatible storage

- Generated SaaS app with S3 storage support at `/tmp/s3-app`; the app was
  configured with `FILESYSTEM_DISK=s3` and `AWS_ENDPOINT_URL=http://127.0.0.1:9000` for the run.
- Local S3-compatible endpoint: Moto server (`moto_server -p 9000`, HTTP).
  MinIO's documented download endpoint returned HTTP 410, so Moto supplied the
  S3 API for this verification. The application used its real S3 SDK path.
- Playwright `operations.spec.ts` — **1 passed (17.2 s)**: authenticated upload,
  worker processing, private download with a session, anonymous download redirect.
- Moto and the generated app are disposable; no test credentials entered the
  repository.

## Broadcast notifications

- Generated SaaS + Customers app at `/tmp/reverb-app`.
- Server: Soketi 1.x (Pusher protocol) under Node 18 at `127.0.0.1:6001`, app
  `app-id`/`app-key`/`app-secret`.
- Frontend built with `VITE_REVERB_APP_KEY=app-key`,
  `VITE_REVERB_HOST=127.0.0.1`, `VITE_REVERB_PORT=6001`,
  `VITE_REVERB_SCHEME=http`.
- Command: `STARTER_E2E_BROADCAST=reverb ... npx playwright test tests/e2e/realtime.spec.ts`
  — **1 passed (11.5 s)**.
- The second tab created a customer; the first tab's notifications page received
  `.notifications.updated` over a private channel and rendered “Customer created”
  without a reload. `/broadcasting/auth` authorized the channel.
- Node 18 was required because Soketi's bundled uWebSockets.js does not load on
  Node 26; the app itself runs on the normal toolchain.

## Gated tests in the template

`templates/base/tests/e2e/otp.spec.ts` runs only with `STARTER_EMAIL_OTP=true`.
`templates/base/tests/e2e/realtime.spec.ts` runs only with
`STARTER_E2E_BROADCAST=reverb`, a Reverb-compatible server and a frontend built
with the matching `VITE_REVERB_*` values. Default E2E runs skip both.
