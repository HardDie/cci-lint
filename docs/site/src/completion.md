# Shell completion

With completion, <kbd>Tab</kbd> finishes commands, flags and names of coding standards.
`cci-lint completion <shell>` prints the script for bash, zsh, fish or PowerShell.

The [Homebrew](install.md#homebrew) package installs completion for bash, zsh and fish by itself.
If it does not work there, see [Shell Completion](https://docs.brew.sh/Shell-Completion) in the docs of Homebrew.

After the setup below, open a new shell.

## Bash

This needs bash 4 or later and the `bash-completion` package, version 2.
Bash of macOS is 3.2: there, use bash from Homebrew.

```sh
mkdir -p ~/.local/share/bash-completion/completions
cci-lint completion bash > ~/.local/share/bash-completion/completions/cci-lint
```

## Zsh

```sh
mkdir -p ~/.zfunc
cci-lint completion zsh > ~/.zfunc/_cci-lint
```

Then add these lines to `~/.zshrc`:

```sh
fpath=(~/.zfunc $fpath)
autoload -Uz compinit && compinit
```

If `~/.zshrc` already runs `compinit`, or loads a framework such as Oh My Zsh, add only the `fpath` line, above it.

If nothing changes, delete the completion cache of zsh, the file `.zcompdump` in your home directory, and open a new shell.

## Fish

```sh
mkdir -p ~/.config/fish/completions
cci-lint completion fish > ~/.config/fish/completions/cci-lint.fish
```

## PowerShell

Create your profile if there is none, and open it:

```powershell
if (!(Test-Path $PROFILE)) { New-Item -Path $PROFILE -ItemType File -Force }
notepad $PROFILE
```

Add this line:

```powershell
cci-lint completion powershell | Out-String | Invoke-Expression
```

## Only the current shell

To try completion without a setup:

| Shell | Command |
|---|---|
| bash | `source <(cci-lint completion bash)` |
| zsh | `source <(cci-lint completion zsh)` |
| fish | `cci-lint completion fish \| source` |
| PowerShell | `cci-lint completion powershell \| Out-String \| Invoke-Expression` |

## After an upgrade

The script asks `cci-lint` itself for commands and flags, so new ones appear without a new script.

`--no-descriptions` makes a script that shows names without their descriptions.
