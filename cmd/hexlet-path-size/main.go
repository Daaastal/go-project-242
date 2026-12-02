// Package main - точка входа в программу
package main

import (
	"context"
	"fmt"
	"os"

	"code/internal/app"
)

func main() {
	os.Exit(run())
}

func run() int {
	if err := app.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)

		return app.ExitCode(err)
	}

	return 0
}
