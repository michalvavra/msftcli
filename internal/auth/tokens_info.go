package auth

import "time"

type TokenInfo struct {
	Account             string `json:"account"`
	AccessTokenPresent  bool   `json:"access_token_present"`
	RefreshTokenPresent bool   `json:"refresh_token_present"`
	AccessTokenExpiry   string `json:"access_token_expiry,omitempty"`
	AccessTokenExpired  bool   `json:"access_token_expired"`
	TokenType           string `json:"token_type,omitempty"`
	Scopes              string `json:"scopes,omitempty"`
}

func GetTokenInfo(account string) (*TokenInfo, error) {
	store, err := NewKeyringStore()
	if err != nil {
		return nil, err
	}
	token, err := store.Load(account)
	if err != nil {
		return nil, err
	}

	info := &TokenInfo{
		Account:             account,
		AccessTokenPresent:  token.AccessToken != "",
		RefreshTokenPresent: token.RefreshToken != "",
		AccessTokenExpired:  !token.Expiry.IsZero() && token.Expiry.Before(time.Now()),
		TokenType:           token.TokenType,
	}
	if !token.Expiry.IsZero() {
		info.AccessTokenExpiry = token.Expiry.UTC().Format(time.RFC3339)
	}
	if scope := token.Extra("scope"); scope != nil {
		if scopeStr, ok := scope.(string); ok {
			info.Scopes = scopeStr
		}
	}
	return info, nil
}
