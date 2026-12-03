<p align="center">
  <img src="assets/icon.png" width="96" alt="">
</p>

<h1 align="center">VS Code Stack Launcher</h1>

<p align="center">
  <strong>Pick a stack, get a ready-to-code VS Code window.</strong><br>
  A tiny, dependency-free launcher for Windows, macOS and Linux.<br>
  <a href="https://schengatto.github.io/vscode-stack-launcher/">Website</a> ·
  <a href="https://github.com/Schengatto/vscode-stack-launcher/releases/latest">Download</a>
</p>

<p align="center">
  <a href="https://github.com/Schengatto/vscode-stack-launcher/releases/latest"><img src="https://img.shields.io/github/v/release/Schengatto/vscode-stack-launcher" alt="Latest release"></a>
  <a href="https://github.com/Schengatto/vscode-stack-launcher/actions/workflows/ci.yml"><img src="https://github.com/Schengatto/vscode-stack-launcher/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/Schengatto/vscode-stack-launcher" alt="MIT License"></a>
</p>

---

VS Code Stack Launcher opens Visual Studio Code with either your **Default** profile
or a **profile dedicated to a development stack**: TypeScript + React, Vue + Nuxt,
Next.js, NestJS, Java, Python, Go, Rust, mobile with Flutter, React Native and Android,
and more. Each stack profile comes with a curated set of the most popular
extensions for that stack, installed automatically the first time you use it.

Your Java tooling stays out of your React projects, your Python linters stay out of
your C++ builds, and every window starts fast and clean.

<p align="center">
  <img src="website/images/launcher-windows.png" width="400" alt="The launcher window on Windows, with the TypeScript + Node + React stack selected">
  <img src="website/images/launcher-windows-mobile.png" width="400" alt="The launcher window on Windows, scrolled to the mobile stacks, with Flutter / Dart selected">
</p>

## Contents

- [Features](#features)
- [Download](#download)
- [Getting started](#getting-started)
- [Usage](#usage)
- [Built-in stacks](#built-in-stacks)
- [Customizing the stacks](#customizing-the-stacks)
- [How it works](#how-it-works)
- [Troubleshooting](#troubleshooting)
- [Building from source](#building-from-source)
- [Contributing](#contributing)
- [Security](#security)
- [License](#license)

## Features

- **One launcher, many stacks.** Choose the Default profile or a stack-specific one from a small native window, a text menu or the command line.
- **Batteries included.** Each stack ships with a curated extension set: language servers, linters, formatters, debuggers and test explorers.
- **A single executable.** About 2 MB, no runtime: nothing else to install (no Go, .NET, Python or Node.js). The stack definitions are built in. On Windows a small installer is available too, or keep the portable ZIP.
- **Right-click a folder.** On Windows the installer adds **Open with VS Code Stack Launcher** to the Explorer and desktop context menu; `--install` adds it to Finder on macOS and to Nautilus, Dolphin and Nemo on Linux. The launcher opens with that folder selected, you only pick the profile.
- **Native look and feel.** A real Win32 window on Windows, with no console flashing; native AppleScript dialogs on macOS; zenity or kdialog dialogs on Linux, with a text menu as fallback.
- **Isolated profiles.** Built on [VS Code Profiles](https://code.visualstudio.com/docs/editor/profiles), so the extensions and settings of one stack never leak into another.
- **Idempotent setup.** Extensions are installed only on the first launch, or when you change the stack definition.
- **Remembers your work.** The last folder opened with each stack is pre-filled next time.
- **Fully customizable.** Add your own stacks or change the extension sets in a plain-text config file.
- **Works with forks and channels.** VS Code, VS Code Insiders, VSCodium, and the Snap and Flatpak builds on Linux.

## Download

Get the latest version from the [Releases page](https://github.com/Schengatto/vscode-stack-launcher/releases/latest):

| Platform | File |
|----------|------|
| Windows 10/11 (x64) | `vscode-stack-launcher-windows-amd64-setup.exe` (installer) or `vscode-stack-launcher-windows-amd64.zip` (portable) |
| Windows 11 on ARM | `vscode-stack-launcher-windows-arm64-setup.exe` (installer) or `vscode-stack-launcher-windows-arm64.zip` (portable) |
| macOS 11+ (Apple silicon) | `vscode-stack-launcher-macos-arm64.tar.gz` |
| macOS 11+ (Intel) | `vscode-stack-launcher-macos-amd64.tar.gz` |
| Linux (x86-64) | `vscode-stack-launcher-linux-amd64.tar.gz` |
| Linux (ARM64) | `vscode-stack-launcher-linux-arm64.tar.gz` |

**Requirements:** VS Code 1.80 or later with the `code` command available, which is the
default with the official installers. On macOS the launcher also finds VS Code, Insiders and
VSCodium in `/Applications` without the `code` command. On Linux, `zenity` (GNOME and most
desktops) or `kdialog` (KDE) enables the graphical dialogs; without them the launcher uses a
text menu.

## Getting started

### Windows

**Installer (recommended).** Run `vscode-stack-launcher-windows-amd64-setup.exe` (or the
`arm64` one). It installs for your user only, without administrator rights, into
`%LOCALAPPDATA%\Programs\VS Code Stack Launcher`, and adds:

- the **VS Code Stack Launcher** Start menu shortcut (right-click it to pin it to the taskbar);
- **Open with VS Code Stack Launcher** in the context menu of folders, of the empty area inside
  a folder and of the desktop. It opens the launcher with that folder already filled in: pick
  the profile and press **Open VS Code**. On Windows 11 the entry is under **Show more options**;
- optionally, a desktop shortcut.

Uninstall it from **Settings → Apps → Installed apps**: that also removes the context menu
entry. For an unattended install run the setup with `/S`.

**Portable ZIP.**

1. Extract the ZIP to a folder of your choice, for example `%LOCALAPPDATA%\Programs\vscode-stack-launcher`.
2. Double-click `vscode-stack-launcher.exe`.
3. Optionally, add it to the Start menu from a terminal:

   ```powershell
   .\vscode-stack-launcher.exe --install
   ```

   Then right-click **VS Code Stack Launcher** in the Start menu and pin it to the taskbar.

> The executable and the installer are not code-signed yet, so Windows SmartScreen may warn you the first
> time. Choose **More info → Run anyway**, or build it yourself from source.

### macOS

```bash
tar -xzf vscode-stack-launcher-macos-arm64.tar.gz   # Intel Macs: macos-amd64
mkdir -p ~/.local/bin && mv vscode-stack-launcher ~/.local/bin/
~/.local/bin/vscode-stack-launcher --install        # creates ~/Applications/VS Code Stack Launcher.app
```

Then open **VS Code Stack Launcher** from Launchpad or Spotlight, and keep it in the Dock if
you like. The app calls the executable where you put it, so run `--install` again if you move it.

`--install` also adds a Finder Quick Action: right-click a folder, then **Quick Actions →
Open with VS Code Stack Launcher**. It works on folders only and opens the first one if you
select several. If it does not show up, enable it in **System Settings → Privacy & Security →
Extensions → Finder** (macOS 13–14) or **General → Login Items & Extensions** (macOS 15+).
To remove it, delete `~/Library/Services/Open with VS Code Stack Launcher.workflow`.

> The executable is not notarized yet. If macOS says it cannot verify the developer, run
> `xattr -d com.apple.quarantine ~/.local/bin/vscode-stack-launcher` once, or build it yourself
> from source.

### Linux

```bash
tar -xzf vscode-stack-launcher-linux-amd64.tar.gz
mkdir -p ~/.local/bin && mv vscode-stack-launcher ~/.local/bin/
vscode-stack-launcher --install   # adds it to your application menu
```

When `zenity` or `kdialog` is installed, `--install` also adds **Open with VS Code Stack Launcher**
to the folder right-click menu of your file manager:

- Nautilus (GNOME Files): **Scripts** submenu; on a file it opens the parent folder;
- Dolphin (KDE): the context menu of a folder; needs KDE Frameworks 5.85 or later;
- Nemo (Cinnamon): the context menu of a folder.

Other file managers (Thunar, Caja and so on) get no right-click entry: use the application menu
entry instead.

The entries live under `$XDG_DATA_HOME` (default `~/.local/share`). To remove them, delete
`nautilus/scripts/Open with VS Code Stack Launcher`,
`kio/servicemenus/vscode-stack-launcher.desktop` and
`nemo/actions/vscode-stack-launcher.nemo_action` there.

## Usage

Start the launcher, pick a stack, choose a folder (or leave it empty for an empty
window) and press **Open VS Code**. Double-clicking a stack works too.

From a terminal:

```bash
vscode-stack-launcher                       # open the launcher
vscode-stack-launcher java ~/dev/orders     # open a folder with a stack directly
vscode-stack-launcher python .              # works great as a shell alias
vscode-stack-launcher --list                # list the available stacks
vscode-stack-launcher --folder ~/dev/orders # open the launcher with this folder selected
vscode-stack-launcher rust --sync           # reinstall / update a profile's extensions
vscode-stack-launcher java . --dry-run      # print the VS Code commands without running them
```

| Option | Description |
|--------|-------------|
| `--list` | List the available stacks and their ids |
| `--folder <folder>` | Open the launcher with this folder selected, for any stack you pick (used by the folder context menu) |
| `--sync` | Reinstall / update the extensions of the selected profile |
| `--dry-run` | Print the VS Code commands instead of running them |
| `--init-config` | Create an editable `stacks.conf` in your user folder |
| `--install` | Add the launcher to the Start menu (Windows), `~/Applications` (macOS) or application menu (Linux) |
| `--tui` | Use the text menu instead of dialogs (macOS, Linux) |
| `--version`, `--help` | Print the version or the help |

## Built-in stacks

Every stack profile also gets a set of **common extensions**:
EditorConfig, GitLens, Error Lens, Todo Tree, DotENV, YAML and Docker.

| Stack | Profile | Extensions |
|-------|---------|------------|
| Default | *(your Default profile)* | No changes |
| TypeScript + Node + React | `TS-Node-React` | ESLint, Prettier, Pretty TypeScript Errors, ES7+ React snippets, Auto Rename Tag, Tailwind CSS IntelliSense, Path IntelliSense, npm IntelliSense, Import Cost, Vitest, Playwright, REST Client |
| TypeScript + Angular | `Angular` | Angular Language Service, Angular Schematics, Angular snippets, ESLint, Prettier, Pretty TypeScript Errors, Path IntelliSense, REST Client |
| TypeScript + Vue + Nuxt | `Vue-Nuxt` | Vue (Official), Nuxtr, Goto Alias, ESLint, Prettier, Pretty TypeScript Errors, Tailwind CSS IntelliSense, Path IntelliSense, Vitest, REST Client |
| TypeScript + Next.js | `NextJS` | ESLint, Prettier, Pretty TypeScript Errors, ES7+ React snippets, Auto Rename Tag, Tailwind CSS IntelliSense, Path IntelliSense, Prisma, Vitest, Playwright |
| TypeScript + NestJS | `NestJS` | ESLint, Prettier, Pretty TypeScript Errors, NestJS snippets, Jest, Prisma, Path IntelliSense, REST Client |
| TypeScript + React Native | `React-Native` | React Native Tools, Expo Tools, ESLint, Prettier, Pretty TypeScript Errors, ES7+ React snippets, Path IntelliSense, Jest |
| Java | `Java` | Extension Pack for Java (language support, debugger, test runner, Maven, Gradle, project manager), SonarQube for IDE, REST Client |
| Java + Spring Boot | `Java-Spring` | Everything in Java, plus the Spring Boot Extension Pack |
| Python | `Python` | Python, Pylance, Python Debugger, Ruff, Mypy Type Checker, autoDocstring, Jupyter, Even Better TOML, REST Client |
| C / C++ | `Cpp` | C/C++ Extension Pack (IntelliSense, debugging, CMake Tools), Better C++ Syntax, Doxygen Documentation Generator |
| Go | `Go` | Go (gopls, Delve, test explorer), REST Client |
| Rust | `Rust` | rust-analyzer, CodeLLDB, Even Better TOML, Dependi |
| C# / .NET | `DotNet` | C# Dev Kit, REST Client |
| PHP | `PHP` | PHP Intelephense, PHP Debug (Xdebug), PHP DocBlocker, PHP Namespace Resolver |
| Flutter / Dart | `Flutter` | Dart, Flutter, Awesome Flutter Snippets, Emulate (Android emulators and iOS simulators) |
| Android (Kotlin / Java) | `Android` | Kotlin Language (language server, debugger), Kotlin syntax, Extension Pack for Java (with Gradle), Android (debugger), Emulate |

The exact extension ids are listed in [`stacks.conf`](assets/stacks.conf).

## Customizing the stacks

Click **Customize stacks…** in the Windows launcher, or run:

```bash
vscode-stack-launcher --init-config
```

This creates an editable copy of the built-in configuration in your user folder:

| Platform | Location |
|----------|----------|
| Windows | `%APPDATA%\vscode-stack-launcher\stacks.conf` |
| macOS | `~/Library/Application Support/vscode-stack-launcher/stacks.conf` |
| Linux | `~/.config/vscode-stack-launcher/stacks.conf` (honours `$XDG_CONFIG_HOME`) |

The format is a simple INI-style file:

```ini
[settings]
code_command =                  # empty = auto-detect code / code-insiders / codium

[common]                        # installed in every stack profile
ext = editorconfig.editorconfig
ext = eamodio.gitlens

[kotlin]                        # stack id, used on the command line
name = Kotlin                   # label shown in the launcher
profile = Kotlin                # VS Code profile name (defaults to the stack id)
ext = fwcd.kotlin
ext = vscjava.vscode-gradle
```

- Lines starting with `#` or `;` are comments.
- Extension ids are the `publisher.name` identifiers shown on each extension's Marketplace page.
- `code_command` accepts things like `code-insiders`, `codium`, `flatpak run com.visualstudio.code` or a full path (quote it if it contains spaces).

The launcher reads the first `stacks.conf` it finds: in your user folder, then next to the
executable, then the built-in one. When you add extensions to a stack, they are installed the
next time you launch it. Extensions removed from the list are **not** uninstalled from the
profile; remove them from VS Code if you no longer want them.

## How it works

The launcher drives the official VS Code command line:

1. On the first launch of a stack it runs `code --profile <Profile> --install-extension <id> ...`,
   which installs the extensions into that profile only. If the profile does not exist yet, VS Code
   refuses the install, so the launcher opens the window first (which creates the profile) and
   then installs the extensions into it.
2. It stores a fingerprint of the extension list, so later launches skip this step until the
   list changes (or you use `--sync`).
3. It opens the window with `code --profile <Profile> <folder>`, or with `--new-window` if you
   didn't pick a folder.

The state (extension fingerprints, last folders, the last install log) lives in the `state`
subfolder of the configuration folder. Delete it to start from scratch. The launcher never
changes the settings of your existing profiles.

## Troubleshooting

**"VS Code was not found"**
: The launcher looks for VS Code on the `PATH` and in the default install folders. If it finds
  nothing, the graphical launcher asks you to select `Code.exe` (or `code.cmd`) on Windows, or the
  VS Code app on macOS, and saves the choice as `code_command` in your `stacks.conf`, so it
  asks only once. From the command line,
  make sure `code --version` works in a new terminal or set `code_command` in `stacks.conf`.

**The Default entry opens a stack profile**
: VS Code remembers the profile last used with each folder. If you opened a folder with the
  Java profile, it reopens with that profile. Switch it back from the *Profiles* menu in VS Code.

**An extension fails to install**
: Check its id in `stacks.conf`, then launch the stack again with **Reinstall / update the profile
  extensions** checked (or `--sync`). The output of the last installation is saved in
  `state/install.log` inside the configuration folder.

**The first launch of a stack is slow**
: That's the one-time extension installation. Depending on your connection it takes from a
  few seconds to a minute; later launches are instant.

## Building from source

You need [Go](https://go.dev/dl/) 1.22 or later. There are no third-party dependencies.

```bash
git clone https://github.com/Schengatto/vscode-stack-launcher.git
cd vscode-stack-launcher
go test ./...

# Linux or macOS
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o vscode-stack-launcher .

# macOS from any OS (use GOARCH=amd64 for Intel Macs)
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o vscode-stack-launcher .

# Windows (from any OS): -H=windowsgui hides the console window
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o vscode-stack-launcher.exe .
```

Release builds also embed the icon and version information into the Windows executable with
[go-winres](https://github.com/tc-hib/go-winres); see [`.github/workflows/release.yml`](.github/workflows/release.yml).

The Windows installer is an [NSIS](https://nsis.sourceforge.io/) 3 script that compiles on any OS
(`apt install nsis`, `brew install makensis`). From the repository root, after building the exe:

```bash
makensis -DVERSION=1.0.0 -DNUMERIC_VERSION=1.0.0.0 -DARCH=amd64 \
  -DSOURCE_EXE=vscode-stack-launcher.exe \
  -DOUTFILE=vscode-stack-launcher-setup.exe \
  installer/windows/installer.nsi
```

## Contributing

Contributions are welcome, especially new stacks and better extension choices.
Please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request. This project
follows the [Contributor Covenant Code of Conduct](CODE_OF_CONDUCT.md). Notable changes are
listed in the [changelog](CHANGELOG.md).

## Security

Please report vulnerabilities privately, as described in [SECURITY.md](SECURITY.md).

## Author

Created and maintained by **Enrico Schintu** ([@Schengatto](https://github.com/Schengatto)),
[enricoschintu.com](https://enricoschintu.com).

## License

Released under the [MIT License](LICENSE).

*Visual Studio Code is a trademark of Microsoft Corporation. This project is not affiliated
with or endorsed by Microsoft.*
