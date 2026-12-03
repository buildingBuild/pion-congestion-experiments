package main

import (
	"fmt"
	"github.com/buildingBuild/pion-congestion-experiments/internal/cli"
	"os"
)

func main() {
	if err := cli.Run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
