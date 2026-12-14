# Renders docs/demo.gif with https://github.com/charmbracelet/vhs: run "make demo".
Output docs/demo.gif

Require gident
Require git

Set Shell bash
Set FontSize 22
Set Width 1100
Set Height 500
Set Padding 28
Set WindowBar Colorful
Set BorderRadius 12
Set Margin 24
Set MarginFill "#d9673a"
Set Theme "Catppuccin Mocha"
Set TypingSpeed 55ms
Set Framerate 24

Hide
Type "export HOME=$(mktemp -d) GIT_CONFIG_NOSYSTEM=1 && unset XDG_CONFIG_HOME SSH_AUTH_SOCK && mkdir ~/shop && cd ~/shop" Enter
Type "git config --global init.defaultBranch main && git init -q" Enter
Type "gident new work --name 'Samuel Doe' --email samuel@work.example --provider github >/dev/null" Enter
Type "gident use work >/dev/null && git config user.name Samuel && git config user.email samuel@home.example" Enter
Type "echo hi > index.html && git add . && clear" Enter
Sleep 1s
Show

Sleep 600ms
Type 'git commit -m "fix: typo"' Sleep 300ms Enter
Sleep 3.5s
Type "gident use work" Sleep 300ms Enter
Sleep 1.8s
Type 'git commit -m "fix: typo"' Sleep 300ms Enter
Sleep 4s
