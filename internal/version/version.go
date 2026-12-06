// Package version carries the build identity injected by GoReleaser.
package version

import "strings"

var (
	// Version is the semantic version of the lps binary.
	Version = "0.1.0-dev"
	// Commit is the Git commit the binary was built from.
	Commit = "local"
	// Date is the build date in RFC 3339.
	Date = "unknown"
)

// ReleasePublicKeys is a comma-separated list of base64 Ed25519 public keys that
// signed the checksums manifest of this release line. GoReleaser injects it with
// -X; a development build leaves it empty and therefore refuses self-updates.
var ReleasePublicKeys = ""

// ReleaseKeys returns the configured trust anchors without empty entries.
func ReleaseKeys() []string {
	keys := make([]string, 0, 2)
	for _, key := range strings.Split(ReleasePublicKeys, ",") {
		if key = strings.TrimSpace(key); key != "" {
			keys = append(keys, key)
		}
	}
	return keys
}
