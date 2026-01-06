package cli

import (
	"context"
	"fmt"
	"io"

	"msftcli/internal/auth"
	"msftcli/internal/config"
	"msftcli/internal/graph"
)

type Context struct {
	Stdout   io.Writer
	Stderr   io.Writer
	Output   OutputMode
	Account  string
	Config   *config.Config
	Renderer Renderer

	GraphClient        *graph.Client
	GraphClientFactory func(ctx context.Context, tokenSource graph.TokenSource) *graph.Client
}

func (c *Context) RendererOrDefault() Renderer {
	if c.Renderer != nil {
		return c.Renderer
	}
	return NewRenderer(c.Stdout, c.Stderr, c.Output)
}

func (c *Context) ResolveAccount(flagValue string) (string, error) {
	account, err := auth.ResolveAccount(flagValue)
	if err != nil {
		return "", err
	}
	return account, nil
}

func (c *Context) Graph(ctx context.Context, account string) (*graph.Client, context.Context, error) {
	if c.GraphClient != nil {
		return c.GraphClient, ctx, nil
	}
	if c.GraphClientFactory == nil {
		return nil, nil, fmt.Errorf("graph client factory is not configured")
	}
	tokenSource, err := auth.TokenSource(account)
	if err != nil {
		return nil, nil, err
	}
	httpCtx := graph.WithTokenSource(ctx, tokenSource)
	return c.GraphClientFactory(httpCtx, tokenSource), httpCtx, nil
}
