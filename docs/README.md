# Documentation map

Laravel Project Starter is a Go creator for Laravel Go and Laravel Rust applications. The authoritative product documentation is the root [`README.md`](../README.md). This directory holds the deeper material.

| Topic | Document |
| --- | --- |
| Product, CLI and supported matrix | [`README.md`](../README.md) |
| Quick start (both backends) | [`getting-started/README.md`](getting-started/README.md) |
| Creator architecture | [`architecture/README.md`](architecture/README.md) |
| Verification and evidence | [`verification/README.md`](verification/README.md) |
| Security model | [`security/README.md`](security/README.md) |
| Testing | [`testing/README.md`](testing/README.md) |
| Deployment of generated apps | [`deployment/README.md`](deployment/README.md) |
| Upstream maintenance | [`upstream/README.md`](upstream/README.md) |
| Research and provenance | [`research/`](research/) |
| Rust-specific generator and modules | [`resource-generator/README.md`](resource-generator/README.md), [`modules/README.md`](modules/README.md) |

The Rust-specific guides under `docs/` describe the Rust Studio template and remain valid for generated Rust applications. The Go Studio Admin guide is `templates/_go/studio/README.md` and `AGENTS.md` in the generated app.

## Evidence rule

Every claim about a supported combination points to a command in `docs/research/compatibility-matrix.md` or `docs/verification/`. A combination that did not run is marked unverified; it is never described as working.
