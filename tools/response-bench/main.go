package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
)

const outputPermissions = 0o755

func main() {
	output := flag.String("out", "", "new directory for the measured response exports")
	flag.Parse()
	if *output == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := measureHardware(ctx, filepath.Clean(*output)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
