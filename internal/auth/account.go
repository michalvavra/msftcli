package auth

import (
	"errors"
	"os"
	"strings"

	"msftcli/internal/config"
)

const EnvAccount = "MSFTCLI_ACCOUNT"

type AccountSource string

const (
	AccountSourceEnv     AccountSource = "env"
	AccountSourceConfig  AccountSource = "config"
	AccountSourceFlag    AccountSource = "flag"
	AccountSourceUnknown AccountSource = ""
)

type ResolvedAccount struct {
	Account string
	Source  AccountSource
}

func ResolveAccount(explicit string) (string, error) {
	resolved, err := ResolveAccountWithSource(explicit)
	if err != nil {
		return "", err
	}
	return resolved.Account, nil
}

func ResolveAccountWithSource(explicit string) (*ResolvedAccount, error) {
	// 1. Environment variable (highest priority)
	if env := strings.TrimSpace(os.Getenv(EnvAccount)); env != "" {
		return &ResolvedAccount{Account: env, Source: AccountSourceEnv}, nil
	}

	// 2. Config default_account
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.DefaultAccount) != "" {
		return &ResolvedAccount{Account: cfg.DefaultAccount, Source: AccountSourceConfig}, nil
	}

	// 3. Explicit --account flag (lowest priority)
	if strings.TrimSpace(explicit) != "" {
		return &ResolvedAccount{Account: explicit, Source: AccountSourceFlag}, nil
	}

	return nil, errors.New("no account; set MSFTCLI_ACCOUNT, run msft config set-account, or use --account")
}
