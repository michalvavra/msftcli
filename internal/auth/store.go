package auth

import "golang.org/x/oauth2"

// AccountCredential holds an OAuth token and the client_id used to obtain it.
type AccountCredential struct {
	Token    *oauth2.Token `json:"token"`
	ClientID string        `json:"client_id"`
}

// DomainSecret holds secrets for a domain (currently just client_secret).
type DomainSecret struct {
	ClientSecret string `json:"client_secret,omitempty"`
}

// Store is the legacy interface for token storage.
// Deprecated: Use CredentialStore instead.
type Store interface {
	Save(account string, token *oauth2.Token) error
	Load(account string) (*oauth2.Token, error)
	List() ([]string, error)
	Remove(account string) error
}

// CredentialStore handles storage of account credentials and domain secrets.
type CredentialStore interface {
	// Account credentials
	SaveCredential(account string, cred *AccountCredential) error
	LoadCredential(account string) (*AccountCredential, error)
	ListAccounts() ([]string, error)
	RemoveAccount(account string) error

	// Domain secrets
	SaveDomainSecret(domain string, secret *DomainSecret) error
	LoadDomainSecret(domain string) (*DomainSecret, error)
	ListDomains() ([]string, error)
	RemoveDomainSecret(domain string) error

	// Bulk operations
	ClearAll() error
}
