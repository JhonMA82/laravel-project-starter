# G15 physical failures — Arch, 2026-12-07

Host: Arch/Omarchy `7.3.6-11-omarchy`, no root. The Docker daemon is inactive
and disabled; the Docker CLI (`29.10.1`) talked to the rootless Podman
(`6.2.1`) Docker-compatible socket for the managed-service case. The normal
managed PostgreSQL acceptance (`scripts/acceptance-docker.sh /tmp/lps-g15 go
postgres`) exited 0: two projects, distinct containers and volumes, restricted
runtime role and stop/restart reconciliation.

## ENOSPC during toolchain extraction

A 32 MiB tmpfs in a user namespace, fresh `HOME`, empty `PATH`:

```sh
/tmp/lps-g15 doctor --backend go --fix --yes
```

Result: real ENOSPC for Go and Node extraction, no completed `go/bin/go`.
A 768 MiB tmpfs retry installed Go 1.27.4 and Node 24.11.0.
Logs: `g15-enospc.log`, `g15-recovery.log`.

## ENOSPC while saving the project journal

A 256 MiB tmpfs held a generated app; the volume was filled and
`lps setup --force` ran. Result:

```text
services finished but the journal could not be saved:
write .../.lps/install.json.tmp: no space left on device
```

The previous `install.json` hash was unchanged; after freeing space the retry
exited 0. Logs: `g15-state-enospc3.log`, `g15-state-recovered3.log`.

## Real network cut

A CONNECT proxy tunnelled then destroyed `dl.google.com:443` and
`nodejs.org:443` after 262,144 bytes. The installer failed with
`unexpected EOF` and left no partial Go. With the proxy removed, the retry
installed Go 1.27.4 and Node 24.11.0. Logs: `g15-net-fail.log`,
`g15-net-ok.log`, `g15-proxy.log`.

## Crash between container creation and journal save

`lps new` on a managed PostgreSQL target was killed with `SIGKILL` after the
container appeared and before the services stage saved its state. The journal
held only `dependencies`; `services.json`, `container.env` and the running
container remained. The rerun:

```sh
lps setup --target /tmp/g15-crash --skip-install --skip-build --skip-verify --skip-admin --no-start
```

exited 0, kept the same container and volume, and recorded
`services`, `migrate` and `secure`. No duplicate container or volume was
created. Logs: `g15-crash-new.log`, `g15-crash-recover.log`.

Limit: the crash injection used the Docker CLI against rootless Podman, not a
Docker daemon. The CI `docker-provisioner` uses real Docker for normal managed
services and restart reconciliation; the crash injection on real Docker was not
run.
