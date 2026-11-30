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

Stacks are defined in [`assets/stacks.conf`](assets/stacks.conf), which is built into the executable.
A good stack:

- targets a language or framework that many developers use;
- includes only **well-maintained, widely adopted** extensions, ideally the official ones from the language or framework maintainers;
- avoids extensions that overlap or conflict, such as two formatters for the same language;
- keeps the list short: it should give a great out-of-the-box experience, not install everything.

Please update the *Built-in stacks* table in the README in the same pull request.

## Working on the code

The launcher is written in Go with **no third-party dependencies**, and it should stay that way.

| Path | Purpose |
|------|---------|
| `main.go`, `cli.go` | Entry point and command line parsing |
| `assets/` | Built-in `stacks.conf` and the application icon |
| `internal/config/` | `stacks.conf` lookup and parsing |
| `internal/launcher/` | Launch plan: extension installation and opening VS Code |
| `internal/vscode/` | Locating the VS Code command |
| `internal/state/` | Remembered folders and installed extension sets |
| `internal/process/` | Platform-specific process handling |
| `internal/ui/` | Native Win32 launcher window (`*_windows.go`), zenity / kdialog dialogs and text menu (`*_unix.go`) |
| `internal/shortcut/` | Start menu shortcut / desktop entry installation |
| `internal/console/` | Attaching the Windows GUI executable to the parent console |
| `internal/fsutil/` | Small file system helpers |

Keep every Go file under 180 lines and nesting shallow: split by responsibility into a new file or package instead.

Before opening a pull request, make sure that:

```bash
gofmt -l .                          # prints nothing
go vet ./... && GOOS=windows go vet ./... && GOOS=darwin go vet ./...
go test ./...
GOOS=windows go build -o /dev/null . && GOOS=linux go build -o /dev/null . && GOOS=darwin go build -o /dev/null .
```

These checks also run automatically on every pull request. Changes to the Windows window or
to the macOS dialogs can't be tested on Linux, so please try them on a real Windows machine or
Mac and mention it in the pull request.

## Pull requests

- One topic per pull request.
- Describe user-visible changes in the `Unreleased` section of [CHANGELOG.md](CHANGELOG.md).
- Use clear commit messages in the imperative mood ("Add Kotlin stack", "Fix folder picker on KDE").
- By contributing, you agree that your contributions are licensed under the MIT License.
