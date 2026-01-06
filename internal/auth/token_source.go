package auth

import (
	"context"
	"fmt"

	"golang.org/x/oauth2"

	"msftcli/internal/config"
)

type savingTokenSource struct {
	base     oauth2.TokenSource
	store    *KeyringStore
	account  string
	clientID string
}

func (s savingTokenSource) Token() (*oauth2.Token, error) {
	token, err := s.base.Token()
	if err != nil {
		return nil, err
	}
	cred := &AccountCredential{
		Token:    token,
		ClientID: s.clientID,
	}
	if err := s.store.SaveCredential(s.account, cred); err != nil {
		return nil, fmt.Errorf("save token failed: %w", err)
	}
	return token, nil
}

// TokenSource returns an auto-refreshing token source that persists refreshed tokens.
func TokenSource(account string) (oauth2.TokenSource, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	store, err := NewKeyringStore()
	if err != nil {
		return nil, err
	}

	cred, err := store.LoadCredential(account)
	if err != nil {
		return nil, err
	}

	// Determine client_id: prefer stored, fall back to config
	clientID := cred.ClientID
	if clientID == "" {
		domainCfg, err := cfg.GetDomainConfig(account)
		if err != nil {
			return nil, err
		}
		clientID = domainCfg.ClientID
	}

	// Load domain config for tenant and redirect_uri
	domainCfg, err := cfg.GetDomainConfig(account)
	if err != nil {
		return nil, err
	}

	// Load domain secret
	domain := config.ExtractDomain(account)
	domainSecret, err := store.LoadDomainSecret(domain)
	if err != nil {
		return nil, fmt.Errorf("failed to load domain secret: %w", err)
	}

	// Build oauth config with the correct client_id
	oauthCfg := oauthConfigFromDomain(domainCfg, domainSecret)
	oauthCfg.ClientID = clientID // Use stored client_id if available

	base := oauthCfg.TokenSource(context.Background(), cred.Token)
	return savingTokenSource{
		base:     oauth2.ReuseTokenSource(cred.Token, base),
		store:    store,
		account:  account,
		clientID: clientID,
	}, nil
}
