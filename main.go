package main

import (
	"fmt"
	"os"

	"github.com/AvogadroSG1/sesame-street-reader/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(cmd.ExitCode(err))
	}
}
