package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"msftcli/internal/config"
)

var defaultScopes = []string{
	"offline_access",
	"User.Read",
	"Mail.ReadWrite",
	"Mail.Send",
	"Calendars.ReadWrite",
}

func Login(account string) error {
	if strings.TrimSpace(account) == "" {
		return errors.New("account email is required")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	domainCfg, err := cfg.GetDomainConfig(account)
	if err != nil {
		return err
	}
	if err := config.ValidateDomainConfig(domainCfg); err != nil {
		return err
	}

	// Load domain secret if available
	store, err := NewKeyringStore()
	if err != nil {
		return err
	}
	domain := config.ExtractDomain(account)
	domainSecret, err := store.LoadDomainSecret(domain)
	if err != nil {
		return fmt.Errorf("failed to load domain secret: %w", err)
	}

	redirectURL, err := url.Parse(domainCfg.RedirectURI)
	if err != nil {
		return fmt.Errorf("invalid redirect_uri: %w", err)
	}
	if redirectURL.Scheme != "http" || redirectURL.Host == "" {
		return errors.New("redirect_uri must be http://localhost:<port>/callback")
	}
	host, port, err := net.SplitHostPort(redirectURL.Host)
	if err != nil || port == "" {
		return errors.New("redirect_uri must include a port")
	}
	if host != "localhost" && host != "127.0.0.1" {
		return errors.New("redirect_uri host must be localhost or 127.0.0.1")
	}

	codeVerifier, err := randomBase64URL(32)
	if err != nil {
		return err
	}
	codeChallenge := codeChallengeS256(codeVerifier)
	state, err := randomBase64URL(16)
	if err != nil {
		return err
	}

	oauthCfg := oauthConfigFromDomain(domainCfg, domainSecret)
	authURL := oauthCfg.AuthCodeURL(
		state,
		oauth2.SetAuthURLParam("code_challenge", codeChallenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("login_hint", account),
	)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc(redirectURL.Path, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			errCh <- errors.New("oauth state mismatch")
			return
		}
		if errStr := query.Get("error"); errStr != "" {
			desc := query.Get("error_description")
			http.Error(w, "authorization failed", http.StatusBadRequest)
			errCh <- fmt.Errorf("authorization failed: %s %s", errStr, desc)
			return
		}
		code := query.Get("code")
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			errCh <- errors.New("authorization code missing")
			return
		}
		io.WriteString(w, "Authentication complete. You can return to the terminal.")
		codeCh <- code
	})

	server := &http.Server{Handler: mux}
	listener, err := net.Listen("tcp", redirectURL.Host)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", redirectURL.Host, err)
	}
	defer listener.Close()

	go func() {
		_ = server.Serve(listener)
	}()

	if err := openBrowser(authURL); err != nil {
		fmt.Fprintf(os.Stderr, "open browser failed: %v\n", err)
		fmt.Fprintf(os.Stderr, "open this URL manually:\n%s\n", authURL)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	var code string
	select {
	case code = <-codeCh:
	case err := <-errCh:
		_ = server.Shutdown(context.Background())
		return err
	case <-ctx.Done():
		_ = server.Shutdown(context.Background())
		return errors.New("authorization timed out")
	}

	_ = server.Shutdown(context.Background())

	token, err := exchangeToken(oauthCfg, code, codeVerifier)
	if err != nil {
		return err
	}

	cred := &AccountCredential{
		Token:    token,
		ClientID: domainCfg.ClientID,
	}
	return store.SaveCredential(account, cred)
}

func oauthConfig(cfg config.Config) *oauth2.Config {
	return &oauth2.Config{
		ClientID:    cfg.ClientID,
		RedirectURL: cfg.RedirectURI,
		Scopes:      defaultScopes,
		Endpoint: oauth2.Endpoint{
			AuthURL:  fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/authorize", cfg.Tenant),
			TokenURL: fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", cfg.Tenant),
		},
	}
}

func oauthConfigFromDomain(dc *config.DomainConfig, secret *DomainSecret) *oauth2.Config {
	scopes := dc.Scopes
	if len(scopes) == 0 {
		scopes = defaultScopes
	}
	cfg := &oauth2.Config{
		ClientID:    dc.ClientID,
		RedirectURL: dc.RedirectURI,
		Scopes:      scopes,
		Endpoint: oauth2.Endpoint{
			AuthURL:  fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/authorize", dc.Tenant),
			TokenURL: fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", dc.Tenant),
		},
	}
	if secret != nil && secret.ClientSecret != "" {
		cfg.ClientSecret = secret.ClientSecret
	}
	return cfg
}

func exchangeToken(cfg *oauth2.Config, code, codeVerifier string) (*oauth2.Token, error) {
	token, err := cfg.Exchange(
		context.Background(),
		code,
		oauth2.SetAuthURLParam("code_verifier", codeVerifier),
	)
	if err != nil {
		return nil, err
	}
	if token.AccessToken == "" {
		return nil, errors.New("token exchange failed: no access_token")
	}
	return token, nil
}

func randomBase64URL(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func codeChallengeS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func openBrowser(target string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{target}
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", target}
	default:
		cmd = "xdg-open"
		args = []string{target}
	}

	return runCommand(cmd, args...)
}
