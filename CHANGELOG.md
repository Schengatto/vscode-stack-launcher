# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- macOS support: native AppleScript dialogs, `--install` creates `~/Applications/VS Code Stack Launcher.app`, and VS Code, Insiders and VSCodium are found in `/Applications` and Homebrew folders.
- When VS Code is not found on macOS, selecting the VS Code app is enough: the launcher uses the `code` command inside the bundle.
- Release archives for macOS (Apple silicon and Intel).
- Windows installer (`vscode-stack-launcher-windows-<arch>-setup.exe`): per-user, no administrator rights, Start menu shortcut, optional desktop shortcut, uninstall from Installed apps. The ZIP stays available as the portable option.
- **Open with VS Code Stack Launcher** in the Windows Explorer and desktop context menu (added by the installer): it opens the launcher with the clicked folder selected.
- **Open with VS Code Stack Launcher** in the Finder (Quick Action) and in Nautilus, Dolphin and Nemo folder context menus, added by `--install` on macOS and Linux.
- `--folder <folder>` opens the launcher with that folder selected for any stack; with a stack id it is the same as `<stack> <folder>`.
- Built-in stacks: TypeScript + Vue + Nuxt, TypeScript + Next.js, TypeScript + NestJS, TypeScript + React Native, Flutter / Dart and Android (Kotlin / Java).

## [0.1.0] - 2026-11-30

First public release.

### Added

- Launcher that opens VS Code with the Default profile or with a profile dedicated to a development stack.
- Built-in stacks: TypeScript + Node + React, TypeScript + Angular, Java, Java + Spring Boot, Python, C / C++, Go, Rust, C# / .NET and PHP, each with a curated extension set.
- Native Win32 window on Windows; zenity or kdialog dialogs on Linux, with a text menu as fallback.
- Command line interface: `--sync`, `--dry-run`, `--list`, `--tui`, `--install`, `--init-config` and `--version`.
- Custom stacks and extension sets through a plain-text `stacks.conf`.
- Support for VS Code, VS Code Insiders, VSCodium, and the Snap and Flatpak builds on Linux.
- Release archives for Windows (x64, ARM64) and Linux (x86-64, ARM64).

[Unreleased]: https://github.com/Schengatto/vscode-stack-launcher/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/Schengatto/vscode-stack-launcher/releases/tag/v0.1.0
