# G17 candidate signed update — Arch, 2026-12-07

A real candidate binary was built with a test trust anchor and updated from a
locally served, signed bundle. No official key, release or tag was used.

- Initial binary: `lps 0.1.0`, built with
  `-X internal/version.ReleasePublicKeys=<test-public-key>`.
- Release asset: `lps_0.2.0_linux_amd64.tar.gz`, containing the new `lps`
  binary built as `0.2.0`.
- `checksums.txt` signed with the test private key using `lps-sign`; the local
  server exposed the release API, archive, checksums and signature.
- Valid update: `./candidate update --api-base http://127.0.0.1:18081 --yes`
  exited 0, installed `0.2.0`, and the replaced binary reported commit `g17`.

Negative cases, all without damaging the current executable:

| Case | Result |
| --- | --- |
| Tampered manifest | `checksums.txt signature does not match any trusted release key`; executable unchanged |
| Unsigned release | `release has no signed checksums.txt; refusing it`; executable unchanged |
| Signature from another key | `signature does not match any trusted release key`; executable unchanged |
| Incorrect archive hash (valid signature) | `release checksum mismatch`; executable unchanged |
| Downgrade (`0.3.0` binary, latest `0.2.0`) | `already up to date`; executable unchanged |

Logs: `update-ok.log`, `update-bad.log`, `neg-unsigned.log`,
`neg-wrongkey.log`, `neg-badhash.log`, `neg-downgrade.log`. The test public
key, checksums and signature are attached; the test private key was not stored
in the repository. This closes the candidate signed-bundle acceptance on Arch;
no public release or tag was published.
