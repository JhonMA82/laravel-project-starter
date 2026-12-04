---
name: studio-admin-enterprise
description: "Use when changing approvals, CSV exports or inbound webhooks in the Go Studio Admin Enterprise profile."
---

# Studio Admin enterprise (Go)

## Approvals

- `starter_approvals` is tenant-scoped by `organization_id`.
- Request: `enterprise.read`; decide: `enterprise.approve`.
- The Go UI uses `waiting`, `approved` and `rejected`; the audit records `approval.request` and `approval.<decision>`.

## Exports

- `POST /enterprise/exports` inserts a `starter_exports` row and queues `jobs.ExportDocuments`.
- The job writes `exports/<id>.csv` under the private local disk, caps at 5,000 rows and marks `ready`/`failed`.
- Download requires `enterprise.export` and the same organization; a foreign export returns 404.
- In tests `QUEUE_CONNECTION=sync`, so the export is ready immediately.

## Inbound webhooks

- Issue an API token with `purpose=webhook`. The raw credential is shown once; the encrypted copy is stored in `signing_secret`.
- The endpoint is `POST /api/v1/webhooks/{token}`.
- Required headers: `X-Webhook-Timestamp`, `X-Webhook-Event-Id`, `X-Webhook-Topic`, `X-Webhook-Signature: sha256=<hmac>`.
- The MAC covers `timestamp + "." + rawBody` with the credential as key; timestamps older/newer than five minutes are rejected.
- `(token_id, event_id)` is unique: a replay returns 409. A bad signature returns 401.
## Outgoing webhooks

- `POST /enterprise/webhooks` registers an endpoint, encrypts its signing secret and flashes the secret once.
- `DispatchWebhook` queues one `jobs.DeliverWebhook` per active endpoint; the job signs `timestamp + "." + body` and retries with `queue.Release` exponential backoff (max five attempts).
- `document.uploaded` and `approval.<decision>` trigger deliveries.
- Deliveries are tenant-scoped; an endpoint from another organization is never selected.

## Tests

`tests/feature/enterprise_test.go` covers approval decisions, member denial, export CSV, valid/replayed/bad webhook signatures and tenant isolation. Run `go test ./tests/...`.
