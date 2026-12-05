// Package assets embeds the catalog, templates and skills that make lps a
// single, standalone executable.
package assets

import "embed"

// FS contains the versioned catalog and the complete template trees.
//
//go:embed all:catalog all:templates all:profiles/examples all:upgrades
var FS embed.FS
