package main

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/MrBentastic/gident/internal/gitcli"
	"github.com/MrBentastic/gident/internal/identity"
	"github.com/MrBentastic/gident/internal/profile"
)

type app struct {
	store    *profile.Store
	git      *gitcli.Client
	resolver *identity.Resolver
}

func newApp() (*app, error) {
	store, err := profile.Open()
	if err != nil {
		return nil, err
	}
	git := gitcli.New()
	return &app{store: store, git: git, resolver: identity.NewResolver(store, git)}, nil
}

var (
	styleError   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	styleSuccess = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	styleInfo    = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	styleBold    = lipgloss.NewStyle().Bold(true)
	styleDim     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleActive  = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
)
