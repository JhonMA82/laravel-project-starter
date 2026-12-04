package main

import (
	"os"

	"github.com/JhonMA82/laravel-project-starter/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
