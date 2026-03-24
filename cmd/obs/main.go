package main

import (
	"context"
	"os"

	"github.com/jdiegosierra/agent-observability-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute(context.Background(), os.Stdout, os.Stderr))
}
