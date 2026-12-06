# Release signing and authenticated updates

## Trust model

- `checksums.txt` is signed with Ed25519. The detached signature is
  `checksums.txt.sig` (base64) and is published beside the checksums.
- Official binaries embed one or more base64 public keys in
  `version.ReleasePublicKeys`, injected by GoReleaser with
  `-X .../internal/version.ReleasePublicKeys={{ .Env.LPS_RELEASE_PUBLIC_KEY }}`.
- `lps update` downloads the **pinned** release selected by `--check`: the asset,
  checksums and signature URLs come from that release response, and `Apply`
  never re-fetches `latest`. It verifies the signature over the exact
  `checksums.txt` bytes, then verifies the archive SHA-256, extracts the binary
  and replaces the executable atomically.
- Missing signature, no configured trust anchor, an unknown key, a bad signature,
  a bad hash, a non-semver version or a downgrade are refused. There is no
  unsigned fallback.
- `--api-base` allows a mirror for availability; the signature is the trust
  boundary, not the URL.
- Semver comparison uses the full `MAJOR.MINOR.PATCH[-prerelease][+build]`
  ordering, so a release older than the running binary is never installed.

## Keys

Generate a pair with the release tool:

```sh
go run ./cmd/lps-sign keygen --private-out lps-release.key --public-out lps-release.pub
```

- Store the base64 private seed as the GitHub Actions secret
  `LPS_RELEASE_SIGNING_KEY`. Do not commit it.
- Store the base64 public key as the repository variable
  `LPS_RELEASE_PUBLIC_KEY`. For rotation it may contain a comma-separated list.
- The release workflow fails before building when either value is missing.
- GoReleaser runs `lps-sign sign`, which signs `dist/checksums.txt`, reads the
  signature back, verifies it, and refuses when the signing key does not match
  `LPS_RELEASE_PUBLIC_KEY` (`--expect-public`). A broken key pair fails before
  publication.
- The workflow then verifies the manifest again and attests build provenance for
  the archives (`actions/attest-build-provenance`). SBOMs come from GoReleaser.

## Rotation and revocation

1. Publish a release signed with the old key that embeds **both** the old and
   the new public keys. This release must still be installable by current
   clients.
2. Switch `LPS_RELEASE_SIGNING_KEY` to the new key and keep both public keys in
   `LPS_RELEASE_PUBLIC_KEY`. The new binary verifies either signature.
3. Remove the old public key in a later release, after the transition release is
   widely installed.

If a signing key is compromised, do not trust further updates from the update
channel: publish a manually verified binary that embeds the replacement anchor,
then remove the compromised key in the following release. There is no online
revocation list; the embedded anchors are the authority.

## Evidence and limits

Executed locally on 2026-12-06:

- Valid signed bundle: `lps update --check` reported `update-available`; `--yes`
  verified the signature and checksum and replaced the executable.
- A signature over different bytes was rejected and the executable stayed
  unchanged.
- An unsigned release was reported as `unknown` with
  `release has no signed checksums.txt; refusing it`.
- A binary built without a trust anchor refused the update with
  `this lps build has no release trust anchor`.
- `lps-sign` rejected a mismatched `--expect-public`.
- Unit tests cover tampered checksums, untrusted signers, bad hashes, downgrade,
  dry-run and write failure.

No public release was published from this environment. The workflow and tooling
are ready; the repository secrets/variables must be configured for a real
release, which needs explicit owner authorization.
