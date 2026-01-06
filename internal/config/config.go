package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DomainConfig holds OAuth configuration for a specific domain.
type DomainConfig struct {
	ClientID    string   `json:"client_id"`
	Tenant      string   `json:"tenant,omitempty"`
	RedirectURI string   `json:"redirect_uri,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
}

type Config struct {
	// Per-domain OAuth configurations
	Domains map[string]DomainConfig `json:"domains,omitempty"`

	// Legacy fields (fallback if no domain match)
	ClientID    string `json:"client_id,omitempty"`
	Tenant      string `json:"tenant,omitempty"`
	RedirectURI string `json:"redirect_uri,omitempty"`

	DefaultAccount string `json:"default_account,omitempty"`
}

const (
	DefaultRedirectURI = "http://localhost:53134/callback"
	DefaultTenant      = "common"
)

// ExtractDomain extracts the domain part from an email (e.g., "user@company.com" -> "@company.com").
func ExtractDomain(email string) string {
	idx := strings.LastIndex(email, "@")
	if idx < 0 {
		return ""
	}
	return email[idx:]
}

// GetDomainConfig returns the OAuth configuration for the given email address.
// It first checks the Domains map, then falls back to legacy root-level config.
func (c *Config) GetDomainConfig(email string) (*DomainConfig, error) {
	domain := ExtractDomain(email)
	if domain == "" {
		return nil, fmt.Errorf("invalid email: %s", email)
	}

	if c.Domains != nil {
		if dc, ok := c.Domains[domain]; ok {
			dc = applyDomainDefaults(dc)
			return &dc, nil
		}
	}

	// Fall back to legacy config
	if c.ClientID != "" {
		return &DomainConfig{
			ClientID:    c.ClientID,
			Tenant:      c.Tenant,
			RedirectURI: c.RedirectURI,
		}, nil
	}

	return nil, fmt.Errorf("no configuration found for domain %s", domain)
}

// SetDomainConfig sets the OAuth configuration for a domain.
func (c *Config) SetDomainConfig(domain string, dc DomainConfig) {
	if c.Domains == nil {
		c.Domains = make(map[string]DomainConfig)
	}
	c.Domains[domain] = dc
}

// RemoveDomainConfig removes the OAuth configuration for a domain.
func (c *Config) RemoveDomainConfig(domain string) bool {
	if c.Domains == nil {
		return false
	}
	if _, ok := c.Domains[domain]; ok {
		delete(c.Domains, domain)
		return true
	}
	return false
}

func applyDomainDefaults(dc DomainConfig) DomainConfig {
	if dc.Tenant == "" {
		dc.Tenant = DefaultTenant
	}
	if dc.RedirectURI == "" {
		dc.RedirectURI = DefaultRedirectURI
	}
	return dc
}

func ConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "msftcli", "config.json"), nil
}

func GetConfigPath() (string, error) {
	return ConfigPath()
}

func Load() (Config, error) {
	var cfg Config
	path, err := ConfigPath()
	if err != nil {
		return cfg, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return cfg, err
		}
	} else if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, err
		}
	}

	if cfg.RedirectURI == "" {
		cfg.RedirectURI = DefaultRedirectURI
	}
	if cfg.Tenant == "" {
		cfg.Tenant = "common"
	}
	return cfg, nil
}

// ValidateOAuth validates the legacy OAuth config fields.
// Deprecated: Use ValidateDomainConfig instead.
func ValidateOAuth(cfg Config) error {
	if cfg.ClientID == "" {
		return errors.New("config missing client_id")
	}
	return nil
}

// ValidateDomainConfig validates a domain configuration.
func ValidateDomainConfig(dc *DomainConfig) error {
	if dc == nil {
		return errors.New("domain config is nil")
	}
	if dc.ClientID == "" {
		return errors.New("domain config missing client_id")
	}
	return nil
}

func Save(cfg Config) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	return nil
}
