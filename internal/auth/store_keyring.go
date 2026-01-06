package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/99designs/keyring"
	"golang.org/x/oauth2"

	"msftcli/internal/config"
)

type KeyringStore struct {
	ring keyring.Keyring
}

const (
	accountPrefix = "account:"
	domainPrefix  = "domain:"
)

var (
	cachedStore     *KeyringStore
	cachedStoreOnce sync.Once
	cachedStoreErr  error
)

// NewKeyringStore returns a cached keyring store instance.
// The keyring is opened once and reused for subsequent calls.
func NewKeyringStore() (*KeyringStore, error) {
	cachedStoreOnce.Do(func() {
		ring, err := openKeyring()
		if err != nil {
			cachedStoreErr = err
			return
		}
		cachedStore = &KeyringStore{ring: ring}
	})
	return cachedStore, cachedStoreErr
}

// Save implements the legacy Store interface.
// It stores the token with an empty client_id for backward compatibility.
func (s *KeyringStore) Save(account string, token *oauth2.Token) error {
	return s.SaveCredential(account, &AccountCredential{
		Token:    token,
		ClientID: "",
	})
}

// Load implements the legacy Store interface.
// It returns just the token, discarding the client_id.
func (s *KeyringStore) Load(account string) (*oauth2.Token, error) {
	cred, err := s.LoadCredential(account)
	if err != nil {
		return nil, err
	}
	return cred.Token, nil
}

// List implements the legacy Store interface.
func (s *KeyringStore) List() ([]string, error) {
	return s.ListAccounts()
}

// Remove implements the legacy Store interface.
func (s *KeyringStore) Remove(account string) error {
	return s.RemoveAccount(account)
}

// SaveCredential stores an account credential (token + client_id).
func (s *KeyringStore) SaveCredential(account string, cred *AccountCredential) error {
	payload, err := json.Marshal(cred)
	if err != nil {
		return err
	}
	return s.ring.Set(keyring.Item{
		Key:  accountKey(account),
		Data: payload,
	})
}

// LoadCredential loads an account credential.
// Handles migration from old format (raw token) to new format (AccountCredential).
func (s *KeyringStore) LoadCredential(account string) (*AccountCredential, error) {
	item, err := s.ring.Get(accountKey(account))
	if err != nil {
		return nil, err
	}

	// Try new format first
	var cred AccountCredential
	if err := json.Unmarshal(item.Data, &cred); err == nil && cred.Token != nil {
		return &cred, nil
	}

	// Fall back to legacy format (raw token)
	var token oauth2.Token
	if err := json.Unmarshal(item.Data, &token); err != nil {
		return nil, fmt.Errorf("failed to unmarshal credential: %w", err)
	}
	return &AccountCredential{
		Token:    &token,
		ClientID: "", // Unknown, will need to be resolved from config
	}, nil
}

// ListAccounts returns all stored account emails.
func (s *KeyringStore) ListAccounts() ([]string, error) {
	keys, err := s.ring.Keys()
	if err != nil {
		return nil, err
	}
	accounts := make([]string, 0, len(keys))
	for _, key := range keys {
		if strings.HasPrefix(key, accountPrefix) {
			accounts = append(accounts, strings.TrimPrefix(key, accountPrefix))
		}
	}
	sort.Strings(accounts)
	return accounts, nil
}

// RemoveAccount removes an account credential.
func (s *KeyringStore) RemoveAccount(account string) error {
	return s.ring.Remove(accountKey(account))
}

// SaveDomainSecret stores a domain secret.
func (s *KeyringStore) SaveDomainSecret(domain string, secret *DomainSecret) error {
	payload, err := json.Marshal(secret)
	if err != nil {
		return err
	}
	return s.ring.Set(keyring.Item{
		Key:  domainKey(domain),
		Data: payload,
	})
}

// LoadDomainSecret loads a domain secret.
func (s *KeyringStore) LoadDomainSecret(domain string) (*DomainSecret, error) {
	item, err := s.ring.Get(domainKey(domain))
	if err != nil {
		if errors.Is(err, keyring.ErrKeyNotFound) {
			return &DomainSecret{}, nil // No secret is valid
		}
		return nil, err
	}
	var secret DomainSecret
	if err := json.Unmarshal(item.Data, &secret); err != nil {
		return nil, fmt.Errorf("failed to unmarshal domain secret: %w", err)
	}
	return &secret, nil
}

// ListDomains returns all domains with stored secrets.
func (s *KeyringStore) ListDomains() ([]string, error) {
	keys, err := s.ring.Keys()
	if err != nil {
		return nil, err
	}
	domains := make([]string, 0)
	for _, key := range keys {
		if strings.HasPrefix(key, domainPrefix) {
			domains = append(domains, strings.TrimPrefix(key, domainPrefix))
		}
	}
	sort.Strings(domains)
	return domains, nil
}

// RemoveDomainSecret removes a domain secret.
func (s *KeyringStore) RemoveDomainSecret(domain string) error {
	return s.ring.Remove(domainKey(domain))
}

func (s *KeyringStore) ClearAll() error {
	keys, err := s.ring.Keys()
	if err != nil {
		return err
	}
	for _, key := range keys {
		if strings.HasPrefix(key, accountPrefix) ||
			strings.HasPrefix(key, domainPrefix) {
			if err := s.ring.Remove(key); err != nil && !errors.Is(err, keyring.ErrKeyNotFound) {
				return err
			}
		}
	}
	return nil
}

func openKeyring() (keyring.Keyring, error) {
	configPath, err := config.ConfigPath()
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	ring, err := keyring.Open(keyring.Config{
		ServiceName:  "msftcli",
		KeychainName: "msftcli",
		AllowedBackends: []keyring.BackendType{
			keyring.KeychainBackend,
			keyring.WinCredBackend,
			keyring.SecretServiceBackend,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("keyring open failed: %w", err)
	}
	return ring, nil
}

func accountKey(account string) string {
	return accountPrefix + account
}

func domainKey(domain string) string {
	return domainPrefix + domain
}
