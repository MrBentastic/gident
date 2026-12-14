# gident

[![Release](https://img.shields.io/github/v/release/MrBentastic/gident)](https://github.com/MrBentastic/gident/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/MrBentastic/gident.svg)](https://pkg.go.dev/github.com/MrBentastic/gident)
[![License: MIT](https://img.shields.io/github/license/MrBentastic/gident)](LICENSE)

Use several Git accounts on one machine without ever committing under the wrong name.

![A commit made under the wrong identity is refused, then accepted after running gident use work](docs/demo.gif)

- **The right identity in every repository**: name, email and SSH key, picked automatically.
- **A guard on every commit**: the wrong account is refused before it reaches the history.
- **Signed commits with your SSH key**, no GPG.
- **One binary** for Linux, macOS and Windows, in English or French.

## Install

Download the archive for your system from the [releases page](https://github.com/MrBentastic/gident/releases) and put the binary in your `PATH`, or build it with Go 1.25 or later:

```
go install github.com/MrBentastic/gident/cmd/gident@latest
```

gident needs `git` 2.34 or later and `ssh-keygen` (OpenSSH 8.4 or later). It runs on Linux, macOS and Windows.

## Quick start

```
gident new work --name "Samuel Doe" --email samuel@work.example --provider github
```

Add the public key it prints to your account, then, in a repository:

```
gident use work
gident status
```

Run `gident` alone for the keyboard interface, in English or French (`gident lang fr`).

## How a profile is chosen

Inside a repository, the first rule that matches wins:

1. **Repo override**: set with `gident use <profile>`, stored in the local Git config, never committed.
2. **Auto-detection**: the host of a remote matches exactly one profile.
3. **Global default**: set with `gident use <profile> --global`.

`gident status` shows the profile and the rule that selected it.

## Commands

| Command | What it does |
|---|---|
| `gident` | Open the keyboard interface |
| `gident list` | List all profiles |
| `gident status` | Show the profile for this repo, and why |
| `gident use <id> [--global]` | Apply a profile here, or set the global default |
| `gident new <id> [--sign]` | Create a profile and its SSH key |
| `gident edit <id> [--yes]` | Change a profile, then offer to update its repos |
| `gident delete <id>` | Delete a profile and its SSH key |
| `gident clone <url> [dir]` | Clone with the profile that matches the URL |
| `gident guard [on\|off]` | Show or change the commit guard in this repo |
| `gident check` | Check profiles, keys and the current repo |
| `gident lang [en\|fr]` | Show or change the language |

## Changing a profile

`gident edit` changes the profile, lists the repositories that still use the previous settings and offers to update them. Add `--yes` to update them without being asked.

gident knows the repositories where you ran `gident use` or `gident clone`. For any other one, run `gident use <id>` in it.

## The commit guard

`gident use` and `gident clone` install a `pre-commit` hook in the repository. It compares the identity Git is about to record as committer with the profile, and stops the commit if they differ.

- An existing shell hook is kept: gident only adds a delimited block to it, and `gident guard off` removes that block.
- When hooks are managed elsewhere (Husky, `core.hooksPath`), gident changes nothing. Add `gident guard verify` to your own hook.
- It is a safety net, not a security control: like any hook, `git commit --no-verify` skips it.

## Signed commits

With `--sign`, commits and tags are signed with the SSH key of the profile, no GPG needed:

```
gident edit work --sign
```

GitHub only shows "Verified" if the public key is also added to your account with the type **Signing Key**. Use `gident edit work --sign=false` to stop signing.

## Files

| What | Where |
|---|---|
| Profiles | `gident/profiles.toml` in your user config directory |
| Known repositories | `gident/repos.toml`, next to the profiles; paths only, never sent anywhere |
| SSH keys | `~/.ssh/gident/<profile>/` |
| SSH hosts | one delimited block in `~/.ssh/config`, the rest is left untouched |

The user config directory is `~/.config` on Linux, `~/Library/Application Support` on macOS and `%AppData%` on Windows.

## Security

- `git`, `ssh-keygen` and `ssh-add` are run with separate arguments, never through a shell.
- Private keys stay on your machine, readable by you only.
- With `gident new --passphrase`, the passphrase goes to the system keychain (Secret Service, Keychain or Credential Manager). gident never writes it to a file or passes it as a command argument.

## History

gident started as a small JavaScript tool for my own accounts. I rewrote it in Go to get a single binary with nothing else to install.

## Development

```
make build   # bin/gident
make test
make vet
```

Bug reports and pull requests are welcome: see [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
