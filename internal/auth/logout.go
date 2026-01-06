package auth

import (
	"errors"

	"github.com/99designs/keyring"
)

func Logout(explicit string, all bool) error {
	store, err := NewKeyringStore()
	if err != nil {
		return err
	}
	if all {
		return store.ClearAll()
	}
	account, err := ResolveAccount(explicit)
	if err != nil {
		return err
	}
	if err := store.Remove(account); err != nil {
		if errors.Is(err, keyring.ErrKeyNotFound) {
			return nil
		}
		return err
	}
	return nil
}
