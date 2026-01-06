package cmd

import (
	"context"
	"errors"

	"msftcli/internal/auth"
	"msftcli/internal/cli"
)

type AuthCmd struct {
	Login  AuthLoginCmd  `cmd:"" help:"Authenticate and store refresh token."`
	Whoami AuthWhoamiCmd `cmd:"" help:"Print resolved account."`
	Tokens AuthTokensCmd `cmd:"" help:"Show token metadata."`
	Logout AuthLogoutCmd `cmd:"" help:"Remove stored tokens."`
	List   AuthListCmd   `cmd:"" help:"List stored accounts."`
	Remove AuthRemoveCmd `cmd:"" help:"Remove account."`
}

type AuthLoginCmd struct {
	Email string `arg:"" name:"email" help:"Account email."`
}

type AuthWhoamiCmd struct{}

type AuthTokensCmd struct{}

type AuthLogoutCmd struct {
	All bool `help:"Remove all accounts."`
}

type AuthListCmd struct{}

type AuthRemoveCmd struct {
	Email string `arg:"" name:"email" help:"Account email."`
}

func (cmd *AuthLoginCmd) Run(ctx context.Context, c *cli.Context) error {
	if err := auth.Login(cmd.Email); err != nil {
		return err
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]string{"status": "ok", "account": cmd.Email})
	}
	return renderer.Message("auth login successful\n")
}

func (cmd *AuthWhoamiCmd) Run(ctx context.Context, c *cli.Context) error {
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]string{"account": account})
	}
	return renderer.Message("%s\n", account)
}

func (cmd *AuthTokensCmd) Run(ctx context.Context, c *cli.Context) error {
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	info, err := auth.GetTokenInfo(account)
	if err != nil {
		return err
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(info)
	}
	return printTokenInfo(renderer, info)
}

func (cmd *AuthLogoutCmd) Run(ctx context.Context, c *cli.Context) error {
	if err := auth.Logout(c.Account, cmd.All); err != nil {
		return err
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]string{"status": "ok"})
	}
	return renderer.Message("auth logout ok\n")
}

func (cmd *AuthListCmd) Run(ctx context.Context, c *cli.Context) error {
	store, err := auth.NewKeyringStore()
	if err != nil {
		return err
	}
	accounts, err := store.List()
	if err != nil {
		return err
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]any{"accounts": accounts})
	}
	rows := make([][]string, 0, len(accounts))
	for _, account := range accounts {
		rows = append(rows, []string{account})
	}
	return renderer.Table([]string{"ACCOUNT"}, rows)
}

func (cmd *AuthRemoveCmd) Run(ctx context.Context, c *cli.Context) error {
	if cmd.Email == "" {
		return errors.New("auth remove: email is required")
	}
	store, err := auth.NewKeyringStore()
	if err != nil {
		return err
	}
	if err := store.Remove(cmd.Email); err != nil {
		return err
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]string{"status": "ok", "account": cmd.Email})
	}
	return renderer.Message("auth remove ok\n")
}

func printTokenInfo(renderer cli.Renderer, info *auth.TokenInfo) error {
	if info == nil {
		return renderer.Message("no token info\n")
	}
	if err := renderer.Message("account\t%s\n", info.Account); err != nil {
		return err
	}
	if err := renderer.Message("access_token_present\t%t\n", info.AccessTokenPresent); err != nil {
		return err
	}
	if err := renderer.Message("refresh_token_present\t%t\n", info.RefreshTokenPresent); err != nil {
		return err
	}
	if info.AccessTokenExpiry != "" {
		if err := renderer.Message("access_token_expiry\t%s\n", info.AccessTokenExpiry); err != nil {
			return err
		}
		if err := renderer.Message("access_token_expired\t%t\n", info.AccessTokenExpired); err != nil {
			return err
		}
	}
	if info.TokenType != "" {
		if err := renderer.Message("token_type\t%s\n", info.TokenType); err != nil {
			return err
		}
	}
	if info.Scopes != "" {
		if err := renderer.Message("scopes\t%s\n", info.Scopes); err != nil {
			return err
		}
	}
	return nil
}
