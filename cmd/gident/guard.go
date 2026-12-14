package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/MrBentastic/gident/internal/gitcli"
	"github.com/MrBentastic/gident/internal/guard"
	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/identity"
)

func newGuardCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "guard",
		Short: i18n.T(i18n.GuardShort),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			git, err := currentRepo()
			if err != nil {
				return err
			}
			installed, err := guard.Installed(git)
			if err != nil {
				return guardError(err)
			}
			if installed {
				fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.GuardIsOn))
			} else {
				fmt.Println(styleInfo.Render("ℹ"), i18n.T(i18n.GuardIsOff))
			}
			return nil
		},
	}
	cmd.AddCommand(newGuardOnCmd(), newGuardOffCmd(), newGuardVerifyCmd())
	return cmd
}

func newGuardOnCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "on",
		Short: i18n.T(i18n.GuardOnShort),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			git, err := currentRepo()
			if err != nil {
				return err
			}
			executable, err := os.Executable()
			if err != nil {
				return err
			}
			if err := guard.Enable(git, executable); err != nil {
				return guardError(err)
			}
			fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.GuardIsOn))
			return nil
		},
	}
}

func newGuardOffCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "off",
		Short: i18n.T(i18n.GuardOffShort),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			git, err := currentRepo()
			if err != nil {
				return err
			}
			if err := guard.Disable(git); err != nil {
				return guardError(err)
			}
			fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.GuardTurnedOff))
			return nil
		},
	}
}

func newGuardVerifyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "verify",
		Short: i18n.T(i18n.GuardVerifyShort),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := newApp()
			if err != nil {
				return err
			}
			return verifyCommitter(a)
		},
	}
}

func verifyCommitter(a *app) error {
	res, err := a.resolver.Resolve()
	if errors.Is(err, identity.ErrNoProfile) {
		return nil
	}
	if err != nil {
		return err
	}
	name, email, err := a.git.CommitterIdentity()
	if err != nil {
		return err
	}
	if res.Matches(name, email) {
		return nil
	}
	return errors.New(i18n.T(i18n.GuardRefused,
		res.ID, string(res.Source), res.Profile.Name, res.Profile.Email, name, email, res.ID))
}

// enableGuardByDefault never fails the caller: the identity is already applied at this point.
func enableGuardByDefault(git *gitcli.Client) {
	executable, err := os.Executable()
	if err == nil {
		var on bool
		if on, err = guard.EnableByDefault(git, executable); err == nil {
			if on {
				fmt.Println(styleSuccess.Render("✓"), i18n.T(i18n.GuardIsOn))
			}
			return
		}
	}
	fmt.Println(styleInfo.Render("ℹ"), guardError(err))
}

func guardError(err error) error {
	switch {
	case errors.Is(err, guard.ErrSharedHooks):
		return errors.New(i18n.T(i18n.GuardErrShared))
	case errors.Is(err, guard.ErrForeignHook):
		return errors.New(i18n.T(i18n.GuardErrForeign))
	default:
		return err
	}
}

func currentRepo() (*gitcli.Client, error) {
	git := gitcli.New()
	if !git.IsRepo() {
		return nil, errors.New(i18n.T(i18n.ErrNotRepo))
	}
	return git, nil
}
