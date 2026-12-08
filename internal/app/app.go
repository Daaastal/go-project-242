// Package app - API запуска и настройки команды
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"code"
	"code/internal/format"

	"github.com/urfave/cli/v3"
)

// ErrUsage - ошибка использования команды
var ErrUsage = errors.New("usage: hexlet-path-size [flags] <path>")

// Коды возвратов из команды
const (
	ExitFailure = 1
	ExitUsage   = 2
)

func createCmd(out, errOut io.Writer) *cli.Command {
	cmd := &cli.Command{
		Name:      "hexlet-path-size",
		Usage:     "print size of a file or directory",
		ArgsUsage: "<path>",
		Writer:    out,
		ErrWriter: errOut,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "human",
				Aliases:     []string{"H"},
				DefaultText: "false",
				Usage:       "human-readable sizes (auto-select unit)",
			},
			&cli.BoolFlag{
				Name:        "all",
				Aliases:     []string{"a"},
				DefaultText: "false",
				Usage:       "include hidden files and directories",
			},
			&cli.BoolFlag{
				Name:        "recursive",
				Aliases:     []string{"r"},
				DefaultText: "false",
				Usage:       "recursive size of directories",
			},
		},
		Action: action,
		OnUsageError: func(_ context.Context, _ *cli.Command, err error, _ bool) error {
			return cli.Exit(err, ExitUsage)
		},
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
	}

	return cmd
}

func action(_ context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return cli.Exit(ErrUsage, ExitUsage)
	}

	path := cmd.Args().First()
	human := cmd.Bool("human")
	all := cmd.Bool("all")
	recursive := cmd.Bool("recursive")

	size, err := code.GetPathSize(path, recursive, human, all)
	if err != nil {
		return cli.Exit(err, ExitFailure)
	}

	res := format.GetStringResult(size, path)
	if _, errPrint := fmt.Fprint(cmd.Writer, res); errPrint != nil {
		return cli.Exit(errPrint, ExitFailure)
	}

	return nil
}

// ExitCode возвращает код завершения для ошибки
func ExitCode(err error) int {
	if err == nil {
		return 0
	}

	var ec cli.ExitCoder
	if errors.As(err, &ec) {
		return ec.ExitCode()
	}

	return ExitFailure
}

// Run - настроить и запустить команду
func Run(ctx context.Context, osArgs []string) error {
	return createCmd(os.Stdout, os.Stderr).Run(ctx, osArgs)
}
