---
name: starter-verification
description: "Use when proving a creator or generated-application change. Runs the real Go, Rust, frontend and HTTP checks, records evidence and refuses to call an unexecuted check a pass."
---

# Verification

## Creator

```sh
go build ./...
go test ./...
go vet ./...
gofmt -l cmd internal
```

## Generated app

```sh
lps new demo --backend <go|rust> --template <clean|studio-admin> --profile <profile> --database <sqlite|postgres> --target /tmp/demo --yes
lps setup --target /tmp/demo
lps verify --target /tmp/demo
```

Then, when applicable:

```sh
cd /tmp/demo
go run . migrate
STARTER_ADMIN_NAME=... STARTER_ADMIN_EMAIL=... STARTER_ADMIN_PASSWORD=... go run . starter:admin
# or: cargo run --locked -- migrate
```

## HTTP evidence

- Unauthenticated `/dashboard` → 302 to `/login`.
- Login with a valid user → 302 to `/dashboard`.
- A user without permission → 403 on the admin route.
- A document owned by another user → 404.
- The Inertia page JSON contains the expected component and `_starter`.

## Recording

- Write the command and the result, not a claim.
- A check that did not run is `not run`, never `pass`.
- Record the date, commit, OS/arch, versions and the exact combination.
- Update `catalog/compatibility.yaml` only with the evidence.
