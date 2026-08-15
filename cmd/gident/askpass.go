package main

import (
	"fmt"
	"os"

	"github.com/MrBentastic/gident/internal/keychain"
	"github.com/MrBentastic/gident/internal/sshkey"
)

// maybeRunAskPass short-circuits main() before cobra parses argv: when invoked as
// SSH_ASKPASS by ssh-add (see sshkey.AddToAgent), print the stored passphrase and exit.
func maybeRunAskPass() bool {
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
