// Command legacy-check runs the Legacy Removal Gate against a checkout.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/JhonMA82/laravel-project-starter/internal/legacy"
)

func main() {
	root := flag.String("root", ".", "repository root")
	asJSON := flag.Bool("json", false, "print JSON")
	flag.Parse()
	report, err := legacy.Check(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "legacy-check:", err)
		os.Exit(1)
	}
	if *asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		_ = encoder.Encode(report)
	} else {
		fmt.Print(legacy.Human(report))
	}
	if !report.OK {
		os.Exit(1)
	}
}
