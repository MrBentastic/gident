# gident

A CLI/TUI to manage multiple Git/SSH identities without losing track of which one is active in a given repo.

## Identity resolution

For any command run inside a repo, the applicable profile is resolved in this order:

1. **Repo override** — set with `gident use <profile>`, stored as `git config --local gident.profile <id>` (never global, never committed).
2. **Auto-detection** — matches the repo's remote host/alias against known profiles.
3. **Global default** — set with `gident use <profile> --global`.

Run `gident status` to see which layer resolved and why.

## Commands

```
gident                    launch the TUI (profile list, n/e/d/g to manage)
gident list                list all profiles
gident status               show the resolved profile for the current repo
gident use <id> [--global]  apply a profile here, or set the global default
gident new <id>             create a profile and generate its SSH key
gident edit <id>            edit a profile's name/email/tags
gident delete <id>          delete a profile and its SSH key
gident clone <url> [dir]    clone using the profile resolved from the URL's host
gident check                validate profile and SSH configuration health
```

## Storage

- Profiles: `~/.config/gident/profiles.toml`
- SSH keys: `~/.ssh/gident/<profile-id>/`
- SSH config: a single marker-delimited block in `~/.ssh/config`, everything else in that file is left untouched.

## Security notes

- All external commands (`git`, `ssh-keygen`, `ssh-add`) run via argv, never through a shell — no command injection surface.
- No blanket `ssh-add -D`: `IdentitiesOnly yes` + per-host `IdentityFile` already isolates keys correctly.
- SSH keys are written with `0600`/`0700` permissions.
- `gident new --passphrase` reads the passphrase without echoing it, and optionally stores it in the OS keychain (Secret Service/gnome-keyring, Keychain, Credential Manager) so `ssh-add` can unlock the key non-interactively via `SSH_ASKPASS` without ever writing the secret to disk or argv.

## Building

```
make build   # bin/gident
make test
make vet
```

`.goreleaser.yaml` is ready for cross-platform releases (linux/darwin, amd64/arm64) once this repo is published.
