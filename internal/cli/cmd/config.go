package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"msftcli/internal/auth"
	"msftcli/internal/cli"
	"msftcli/internal/config"
)

type ConfigCmd struct {
	SetAccount ConfigSetAccountCmd `cmd:"" name:"set-account" help:"Set default account interactively."`
	GetAccount ConfigGetAccountCmd `cmd:"" name:"get-account" help:"Show current default account."`
	Show       ConfigShowCmd       `cmd:"" help:"Show all configuration."`
	Domain     ConfigDomainCmd     `cmd:"" help:"Manage domain configurations."`
}

type ConfigDomainCmd struct {
	Add       ConfigDomainAddCmd       `cmd:"" help:"Add or update domain configuration."`
	SetSecret ConfigDomainSetSecretCmd `cmd:"" name:"set-secret" help:"Set client secret for a domain."`
	List      ConfigDomainListCmd      `cmd:"" help:"List configured domains."`
	Show      ConfigDomainShowCmd      `cmd:"" help:"Show domain configuration."`
	Remove    ConfigDomainRemoveCmd    `cmd:"" help:"Remove domain configuration."`
}

type ConfigDomainAddCmd struct {
	Domain      string `arg:"" help:"Domain pattern (e.g. @company.com)."`
	ClientID    string `required:"" name:"client-id" help:"OAuth client ID."`
	Tenant      string `name:"tenant" help:"Azure AD tenant (default: common)."`
	RedirectURI string `name:"redirect-uri" help:"OAuth redirect URI."`
}

type ConfigDomainSetSecretCmd struct {
	Domain string `arg:"" help:"Domain pattern (e.g. @company.com)."`
	Secret string `help:"Client secret (prompts if not provided)."`
}

type ConfigDomainListCmd struct{}

type ConfigDomainShowCmd struct {
	Domain string `arg:"" help:"Domain pattern (e.g. @company.com)."`
}

type ConfigDomainRemoveCmd struct {
	Domain string `arg:"" help:"Domain pattern (e.g. @company.com)."`
}

type ConfigSetAccountCmd struct{}

type ConfigGetAccountCmd struct{}

type ConfigShowCmd struct{}

func (cmd *ConfigSetAccountCmd) Run(ctx context.Context, c *cli.Context) error {
	store, err := auth.NewKeyringStore()
	if err != nil {
		return err
	}
	accounts, err := store.List()
	if err != nil {
		return err
	}
	account, err := config.PromptAccount(ctx, accounts, c.Stdout, c.Stderr)
	if err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	cfg.DefaultAccount = account
	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]string{"default_account": account})
	}
	return renderer.Message("default account set to: %s\n", account)
}

func (cmd *ConfigGetAccountCmd) Run(ctx context.Context, c *cli.Context) error {
	cfg := c.Config
	if cfg == nil {
		loaded, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}
		cfg = &loaded
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		value := cfg.DefaultAccount
		if value == "" {
			return renderer.JSON(map[string]any{"default_account": nil})
		}
		return renderer.JSON(map[string]any{"default_account": value})
	}

	if cfg.DefaultAccount == "" {
		return renderer.Message("no default account set\nSet one with: msft config set-account\n")
	}
	return renderer.Message("%s\n", cfg.DefaultAccount)
}

func (cmd *ConfigShowCmd) Run(ctx context.Context, c *cli.Context) error {
	cfg := c.Config
	if cfg == nil {
		loaded, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}
		cfg = &loaded
	}

	configPath, err := config.GetConfigPath()
	if err != nil {
		return fmt.Errorf("failed to get config path: %w", err)
	}

	// Resolve active account with source
	resolved, _ := auth.ResolveAccountWithSource("")
	var activeAccount, accountSource string
	if resolved != nil {
		activeAccount = resolved.Account
		accountSource = string(resolved.Source)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]any{
			"config_path":     configPath,
			"default_account": cfg.DefaultAccount,
			"active_account":  activeAccount,
			"account_source":  accountSource,
			"client_id":       cfg.ClientID,
			"tenant":          cfg.Tenant,
			"redirect_uri":    cfg.RedirectURI,
			"domains":         cfg.Domains,
		})
	}

	if err := renderer.Message("Config file: %s\n\n", configPath); err != nil {
		return err
	}

	rows := [][]string{
		{"default_account", cfg.DefaultAccount},
	}

	// Show active account and source
	if activeAccount != "" {
		rows = append(rows, []string{"active_account", activeAccount})
		rows = append(rows, []string{"account_source", accountSource})
	}

	// Show legacy config if present
	if cfg.ClientID != "" {
		rows = append(rows, []string{"client_id (legacy)", cfg.ClientID})
		rows = append(rows, []string{"tenant (legacy)", cfg.Tenant})
		rows = append(rows, []string{"redirect_uri (legacy)", cfg.RedirectURI})
	}

	// Show domain count
	domainCount := 0
	if cfg.Domains != nil {
		domainCount = len(cfg.Domains)
	}
	rows = append(rows, []string{"domains_configured", fmt.Sprintf("%d", domainCount)})

	if err := renderer.Table([]string{"SETTING", "VALUE"}, rows); err != nil {
		return err
	}

	if domainCount > 0 {
		if err := renderer.Message("\nDomains (use 'msft config domain list' for details):\n"); err != nil {
			return err
		}
		for domain := range cfg.Domains {
			if err := renderer.Message("  %s\n", domain); err != nil {
				return err
			}
		}
	}

	return nil
}

// Domain commands

func (cmd *ConfigDomainAddCmd) Run(ctx context.Context, c *cli.Context) error {
	domain := cmd.Domain
	if !strings.HasPrefix(domain, "@") {
		return errors.New("domain must start with @ (e.g. @company.com)")
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	dc := config.DomainConfig{
		ClientID:    cmd.ClientID,
		Tenant:      cmd.Tenant,
		RedirectURI: cmd.RedirectURI,
	}
	cfg.SetDomainConfig(domain, dc)

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]any{
			"domain":       domain,
			"client_id":    dc.ClientID,
			"tenant":       dc.Tenant,
			"redirect_uri": dc.RedirectURI,
		})
	}
	return renderer.Message("domain %s configured\n", domain)
}

func (cmd *ConfigDomainSetSecretCmd) Run(ctx context.Context, c *cli.Context) error {
	domain := cmd.Domain
	if !strings.HasPrefix(domain, "@") {
		return errors.New("domain must start with @ (e.g. @company.com)")
	}

	secret := strings.TrimSpace(cmd.Secret)
	if secret == "" {
		var err error
		secret, err = promptSecret(c.Stderr, "Client secret: ")
		if err != nil {
			return err
		}
	}
	if secret == "" {
		return errors.New("client secret is required")
	}

	store, err := auth.NewKeyringStore()
	if err != nil {
		return err
	}

	domainSecret := &auth.DomainSecret{
		ClientSecret: secret,
	}
	if err := store.SaveDomainSecret(domain, domainSecret); err != nil {
		return fmt.Errorf("failed to save domain secret: %w", err)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]string{"domain": domain, "status": "secret stored"})
	}
	return renderer.Message("client secret stored for %s\n", domain)
}

func (cmd *ConfigDomainListCmd) Run(ctx context.Context, c *cli.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	store, err := auth.NewKeyringStore()
	if err != nil {
		return err
	}

	domainsWithSecrets, err := store.ListDomains()
	if err != nil {
		return fmt.Errorf("failed to list domain secrets: %w", err)
	}
	secretSet := make(map[string]bool)
	for _, d := range domainsWithSecrets {
		secretSet[d] = true
	}

	renderer := c.RendererOrDefault()

	if cfg.Domains == nil || len(cfg.Domains) == 0 {
		if c.Output == cli.OutputJSON {
			return renderer.JSON(map[string]any{"domains": []any{}})
		}
		return renderer.Message("no domains configured\n")
	}

	if c.Output == cli.OutputJSON {
		domains := make([]map[string]any, 0, len(cfg.Domains))
		for domain, dc := range cfg.Domains {
			domains = append(domains, map[string]any{
				"domain":       domain,
				"client_id":    dc.ClientID,
				"tenant":       dc.Tenant,
				"redirect_uri": dc.RedirectURI,
				"has_secret":   secretSet[domain],
			})
		}
		return renderer.JSON(map[string]any{"domains": domains})
	}

	rows := make([][]string, 0, len(cfg.Domains))
	for domain, dc := range cfg.Domains {
		hasSecret := "no"
		if secretSet[domain] {
			hasSecret = "yes"
		}
		tenant := dc.Tenant
		if tenant == "" {
			tenant = config.DefaultTenant
		}
		rows = append(rows, []string{domain, dc.ClientID, tenant, hasSecret})
	}
	return renderer.Table([]string{"DOMAIN", "CLIENT_ID", "TENANT", "HAS_SECRET"}, rows)
}

func (cmd *ConfigDomainShowCmd) Run(ctx context.Context, c *cli.Context) error {
	domain := cmd.Domain
	if !strings.HasPrefix(domain, "@") {
		return errors.New("domain must start with @ (e.g. @company.com)")
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if cfg.Domains == nil {
		return fmt.Errorf("domain %s not configured", domain)
	}
	dc, ok := cfg.Domains[domain]
	if !ok {
		return fmt.Errorf("domain %s not configured", domain)
	}

	store, err := auth.NewKeyringStore()
	if err != nil {
		return err
	}
	domainSecret, err := store.LoadDomainSecret(domain)
	if err != nil {
		return fmt.Errorf("failed to load domain secret: %w", err)
	}
	hasSecret := domainSecret != nil && domainSecret.ClientSecret != ""

	tenant := dc.Tenant
	if tenant == "" {
		tenant = config.DefaultTenant
	}
	redirectURI := dc.RedirectURI
	if redirectURI == "" {
		redirectURI = config.DefaultRedirectURI
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]any{
			"domain":       domain,
			"client_id":    dc.ClientID,
			"tenant":       tenant,
			"redirect_uri": redirectURI,
			"scopes":       dc.Scopes,
			"has_secret":   hasSecret,
		})
	}

	rows := [][]string{
		{"domain", domain},
		{"client_id", dc.ClientID},
		{"tenant", tenant},
		{"redirect_uri", redirectURI},
		{"has_secret", fmt.Sprintf("%t", hasSecret)},
	}
	if len(dc.Scopes) > 0 {
		rows = append(rows, []string{"scopes", strings.Join(dc.Scopes, ", ")})
	}
	return renderer.Table([]string{"SETTING", "VALUE"}, rows)
}

func (cmd *ConfigDomainRemoveCmd) Run(ctx context.Context, c *cli.Context) error {
	domain := cmd.Domain
	if !strings.HasPrefix(domain, "@") {
		return errors.New("domain must start with @ (e.g. @company.com)")
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if !cfg.RemoveDomainConfig(domain) {
		return fmt.Errorf("domain %s not configured", domain)
	}

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Also remove domain secret if exists
	store, err := auth.NewKeyringStore()
	if err != nil {
		return err
	}
	_ = store.RemoveDomainSecret(domain) // Ignore error if not found

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]string{"domain": domain, "status": "removed"})
	}
	return renderer.Message("domain %s removed\n", domain)
}

func promptSecret(prompt io.Writer, label string) (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprint(prompt, label)
		bytes, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(prompt)
		if err != nil {
			return "", err
		}
		return string(bytes), nil
	}
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}
