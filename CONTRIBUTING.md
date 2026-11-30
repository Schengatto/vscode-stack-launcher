# Contributing

Thanks for taking the time to contribute! Bug reports, new stacks and improvements
to the existing extension sets are all welcome.

By participating in this project you agree to follow its [Code of Conduct](CODE_OF_CONDUCT.md).
Security issues must not be reported in public issues: see [SECURITY.md](SECURITY.md).

## Reporting bugs

Open an issue and include:

- your operating system and version;
- the launcher version (`vscode-stack-launcher --version`);
- your VS Code version (`code --version`);
- the output of the same command run with `--dry-run`, if relevant;
- the content of `state/install.log` in the configuration folder, if an extension failed to install.

## Proposing a new stack

Stacks are defined in [`stacks.conf`](stacks.conf), which is built into the executable.
A good stack:

- targets a language or framework that many developers use;
- includes only **well-maintained, widely adopted** extensions, ideally the official ones from the language or framework maintainers;
- avoids extensions that overlap or conflict, such as two formatters for the same language;
- keeps the list short: it should give a great out-of-the-box experience, not install everything.

Please update the *Built-in stacks* table in the README in the same pull request.

## Working on the code

The launcher is written in Go with **no third-party dependencies**, and it should stay that way.

| File | Purpose |
|------|---------|
| `main.go` | Command line parsing and entry point |
| `config.go` | `stacks.conf` lookup and parsing |
| `launcher.go` | Launch plan: extension installation and opening VS Code |
| `ui_windows.go` | Native Win32 launcher window |
| `ui_unix.go` | zenity / kdialog dialogs and text menu |
| `proc_*.go` | Platform-specific process handling |

Before opening a pull request, make sure that:

```bash
gofmt -l .                          # prints nothing
go vet ./... && GOOS=windows go vet ./...
go test ./...
GOOS=windows go build -o /dev/null . && GOOS=linux go build -o /dev/null .
```

These checks also run automatically on every pull request. Changes to the Windows window
can't be tested on Linux, so please try them on a real Windows machine and mention it in
the pull request.

## Pull requests

- One topic per pull request.
- Describe user-visible changes in the `Unreleased` section of [CHANGELOG.md](CHANGELOG.md).
- Use clear commit messages in the imperative mood ("Add Kotlin stack", "Fix folder picker on KDE").
- By contributing, you agree that your contributions are licensed under the MIT License.
