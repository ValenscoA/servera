// Command servera is the Servera CLI (and, with `servera mcp`, its MCP server).
package main

import (
	"os"

	"github.com/servera-build/servera/internal/cli"
)

var version = "dev"

func main() {
	cli.Version = version
	os.Exit(cli.Execute())
}
