// Package version carries the build identity injected by GoReleaser.
package version

var (
	// Version is the semantic version of the lps binary.
	Version = "0.1.0-dev"
	// Commit is the Git commit the binary was built from.
	Commit = "local"
	// Date is the build date in RFC 3339.
	Date = "unknown"
)
