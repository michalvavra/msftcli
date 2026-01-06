package graph

import (
	"context"
	"net/http"

	"golang.org/x/oauth2"
)

type tokenKey struct{}

type TokenSource = oauth2.TokenSource

// WithTokenSource returns a context carrying a token source for requests.
func WithTokenSource(ctx context.Context, src oauth2.TokenSource) context.Context {
	return context.WithValue(ctx, tokenKey{}, src)
}

// NewHTTPClient returns an authenticated http.Client using the provided token source.
func NewHTTPClient(ctx context.Context, src oauth2.TokenSource) *http.Client {
	if src == nil {
		return http.DefaultClient
	}
	return oauth2.NewClient(ctx, src)
}
