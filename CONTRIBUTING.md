# Contributing to gident

Thanks for stopping by. gident is a small project maintained by one person, so a clear report or a short pull request goes a long way.

## Report a bug

[Open an issue](https://github.com/MrBentastic/gident/issues/new) with:

- what you ran, what you expected and what happened
- the output of `gident --version` and `git --version`, and your system
- the output of `gident status` or `gident check`, if it helps

Replace names, emails and paths you do not want to share. **Never paste a private key.**

## Report a security problem

gident handles SSH keys, so please do not open a public issue for a vulnerability. Use [Report a vulnerability](https://github.com/MrBentastic/gident/security/advisories/new) instead: only the maintainer sees it.

## Suggest a feature

Open an issue before writing the code, and describe the problem rather than the solution. gident does one thing: use the right Git identity in the right place. Ideas that serve it are welcome, the others will get a kind no.

## Set up the project

You need Go 1.25 or later, `git` 2.34 or later and `ssh-keygen`.

```
git clone https://github.com/MrBentastic/gident.git
cd gident
make build
make test
```

The end-to-end tests create real profiles, keys and commits in a temporary home directory. Your own `~/.ssh` and gident profiles are left alone. When you try `bin/gident` by hand, it uses your real ones.

## Find your way around

| Path | What it holds |
|---|---|
| `cmd/gident` | Commands, keyboard interface and end-to-end tests |
| `internal/identity` | Which profile applies to a repository, and why |
| `internal/profile` | The profile store |
| `internal/guard` | The `pre-commit` hook |
| `internal/sshkey`, `internal/signing` | SSH keys, SSH config and signed commits |
| `internal/i18n` | Every message, in English and French |

## Send a pull request

- **One change per pull request.** Small ones are reviewed faster.
- **Run `gofmt`, `make vet` and `make test`** before pushing.
- **Add a test** when you fix a bug or touch `~/.ssh/config`, Git config or hooks. A mistake there can lock someone out of their servers.
- **Write messages in both languages.** A test fails if one is missing. If your French is rusty, say so in the pull request and we will sort it out.
- **Use [Conventional Commits](https://www.conventionalcommits.org)**, for example `fix(clone): support https urls`.

And check your commit identity before you push. It would be a little awkward here.

## License

By contributing, you agree that your work is released under the [MIT license](LICENSE).
