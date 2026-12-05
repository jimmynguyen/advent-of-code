package main

import (
	"context"
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/jimmynguyen/advent-of-code/cli/cmd"
)

func main() {
	ctx := context.Background()

	if err := cmd.New().ExecuteContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", color.RedString("Error: %v", err))
		os.Exit(1)
	}
}
