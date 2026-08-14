// Package keychain stores SSH key passphrases in the OS secret store (Secret
// Service/gnome-keyring on Linux, Keychain on macOS, Credential Manager on
// Windows) so gident can unlock keys for ssh-agent without re-prompting.
package keychain

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const service = "gident"

func SetPassphrase(profileID, passphrase string) error {
	return keyring.Set(service, profileID, passphrase)
}

func GetPassphrase(profileID string) (string, error) {
	return keyring.Get(service, profileID)
}

func HasPassphrase(profileID string) bool {
	_, err := keyring.Get(service, profileID)
	return err == nil
}

func DeletePassphrase(profileID string) error {
	err := keyring.Delete(service, profileID)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}
