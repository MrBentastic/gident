package main

import (
	"fmt"

	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/keychain"
	"github.com/MrBentastic/gident/internal/signing"
	"github.com/MrBentastic/gident/internal/sshkey"
)

// syncFiles regenerates every file derived from the profile store.
func (a *app) syncFiles() error {
	entries, err := a.store.List()
	if err != nil {
		return err
	}
	if err := sshkey.SyncConfig(entries); err != nil {
		return err
	}
	return signing.SyncAllowedSigners(entries)
}

func unlockKey(id string) {
	if !keychain.HasPassphrase(id) {
		return
	}
	if err := sshkey.AddToAgent(id); err != nil {
		fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.AgentLoadFail, err))
	}
}
