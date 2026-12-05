package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Macthoir/cairn-durable-agent-execution/pkg/version"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] != "version" {
		fmt.Fprintln(stderr, "Usage: cairn version")
		return 2
	}

	if _, err := fmt.Fprintln(stdout, version.Version); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
