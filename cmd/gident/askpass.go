package main

import (
	"fmt"
	"os"

	"github.com/MrBentastic/gident/internal/keychain"
	"github.com/MrBentastic/gident/internal/sshkey"
)

// maybeRunAskPass short-circuits main() before cobra parses argv: when invoked as
// SSH_ASKPASS by ssh-add or ssh-keygen, print the passphrase and exit.
func maybeRunAskPass() bool {
	if pass := os.Getenv(sshkey.NewPassphraseEnv); pass != "" {
		fmt.Print(pass)
		return true
	}

	id := os.Getenv(sshkey.AskPassEnv)
	if id == "" {
		return false
	}

	pass, err := keychain.GetPassphrase(id)
	if err != nil {
		os.Exit(1)
	}
	fmt.Print(pass)
	return true
}
