package main

import (
	"context"
	"fmt"
	"os"

	"github.com/alecthomas/kong"

	"msftcli/internal/cli"
	"msftcli/internal/cli/cmd"
	"msftcli/internal/config"
	"msftcli/internal/graph"
)

func main() {
	exitCode := run(os.Args, os.Stdout, os.Stderr)
	os.Exit(exitCode)
}

func run(args []string, stdout, stderr *os.File) int {
	root := cmd.Root{}
	parser, err := kong.New(&root,
		kong.Name("msft"),
		kong.Description("Microsoft 365 CLI"),
		kong.UsageOnError(),
		kong.BindTo(context.Background(), (*context.Context)(nil)),
		kong.ConfigureHelp(kong.HelpOptions{Compact: true}),
	)
	if err != nil {
		fmt.Fprintf(stderr, "msft: %s\n", err.Error())
		return 1
	}
	ctx, err := parser.Parse(args[1:])
	if err != nil {
		fmt.Fprintf(stderr, "msft: %s\nTry 'msft --help'\n", err.Error())
		return 2
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(stderr, "msft: failed to load config: %s\n", err.Error())
		return 1
	}

	outputMode, err := cli.ResolveOutputMode(root.JSON, root.Plain)
	if err != nil {
		fmt.Fprintf(stderr, "msft: %s\n", err.Error())
		return 1
	}

	rootCtx := cli.Context{
		Stdout:   stdout,
		Stderr:   stderr,
		Output:   outputMode,
		Account:  root.Account,
		Config:   &cfg,
		Renderer: cli.NewRenderer(stdout, stderr, outputMode),
		GraphClientFactory: func(ctx context.Context, tokenSource graph.TokenSource) *graph.Client {
			return graph.NewClient(graph.NewHTTPClient(ctx, tokenSource))
		},
	}

	if err := ctx.Run(&rootCtx); err != nil {
		fmt.Fprintf(stderr, "msft: %s\n", err.Error())
		return 1
	}
	return 0
}
