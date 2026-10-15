// Package main implements the Five Letters console game.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	seed := flag.Int64("seed", time.Now().UnixNano(), "seed for reproducible games")
	flag.Parse()

	if err := run(os.Stdin, os.Stdout, seed); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
