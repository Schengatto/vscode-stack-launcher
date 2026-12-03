# Context Menu on Linux and macOS Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `--install` adds an "Open with VS Code Stack Launcher" right-click entry for folders on Linux file managers and in macOS Finder, running `<exe> --folder <path>`.

**Architecture:** File contents are pure functions in untagged files of `internal/shortcut` (tested on every OS, like `app_bundle_contents.go`); thin OS-tagged files write them from `Install()`.

**Tech Stack:** Go (stdlib only). Go toolchain: `.tmp/gotool/go/bin/go.exe` (not on PATH).

**Spec:** `docs/superpowers/specs/2026-12-03-context-menu-linux-macos-design.md`

## Global Constraints

- Entry title, verbatim: `Open with VS Code Stack Launcher`.
- Every entry runs the resolved executable (`fsutil.ResolvedExecutablePath()`) with `--folder <path>`.
- Logic files ≤ 180 lines; no code comments; English names; shallow nesting.
- Shell scripts quote the executable with `shellSingleQuoted` (`app_bundle_contents.go:40`).
- Write files with `fsutil.WriteFileCreatingDirs`; scripts and KF6 service menu chmod `0o755`.
- No edits to files shared with other apps; no uninstall command.

## Review Focus

- Executable path with spaces or a single quote: scripts must still exec it (`shellSingleQuoted`); desktop `Exec` must quote it with `"` and escape `"`, `` ` ``, `$`, `\` per the Desktop Entry spec.
- Nautilus script run from the background (no argument): must open `$PWD`.
- Linux without zenity/kdialog: no context menu files written, message printed.
- Finder Quick Action receiving several folders: opens the first one only (one launcher window).
- `pbs` missing or failing on macOS: `--install` still succeeds.

---

### Task 1: Linux file manager entries

**Files:**
- Create: `internal/shortcut/context_menu_contents.go` (untagged, pure)
- Create: `internal/shortcut/context_menu_contents_test.go`
- Create: `internal/shortcut/context_menu_xdg.go` (`//go:build !windows && !darwin`)
- Modify: `internal/shortcut/shortcut_xdg.go:26-47` (call the writer when `!opensInTerminal`)

**Interfaces:**
- Produces: `const contextMenuTitle = "Open with VS Code Stack Launcher"`, `desktopExecQuoted(executable string) string`, `openFolderDesktopEntry(executable string) string`, `nautilusScript(executable string) string`, `dolphinServiceMenu(executable string) string`, `nemoAction(executable string) string`, `installFileManagerEntries(dataHome, executable string) ([]string, error)` (returns written paths).

- [ ] **Step 1: Write the failing tests** in `context_menu_contents_test.go`:
  - `TestDesktopExecQuotedEscapesReservedCharacters`: `desktopExecQuoted("/opt/my apps/a\"b$c")` == `"\"/opt/my apps/a\\\\\"b\\\\$c\""` (Desktop Entry spec: quoting escape `\"`, then the string-value escape doubles the backslash, so the file holds `"/opt/my apps/a\\"b\\$c"`).
  - `TestOpenFolderDesktopEntry`: contains `MimeType=inode/directory;`, `NoDisplay=true`, `Exec="/opt/vsl" --folder %f`, `Name=VS Code Stack Launcher`.
  - `TestNautilusScriptUsesSelectionOrCurrentFolder`: starts with `#!/bin/sh\n`, contains `exec '/opt/it'\''s/vsl' --folder "${1:-$PWD}"`.
  - `TestDolphinServiceMenu`: contains `MimeType=inode/directory;`, `Actions=openWithStackLauncher;`, `Name=Open with VS Code Stack Launcher`, `Exec="/opt/vsl" --folder %f`, `X-KDE-ServiceTypes=KonqPopupMenu/Plugin`, `Type=Service`.
  - `TestNemoAction`: contains `[Nemo Action]`, `Name=Open with VS Code Stack Launcher`, `Exec="/opt/vsl" --folder %F`, `Selection=s`, `Extensions=dir;`.
- [ ] **Step 2: Run** `.tmp/gotool/go/bin/go.exe test ./internal/shortcut/ -run 'Desktop|Nautilus|Dolphin|Nemo'` — expect FAIL (undefined).
- [ ] **Step 3: Implement** the pure functions in `context_menu_contents.go`; then `installFileManagerEntries` in `context_menu_xdg.go` writing, under `dataHome`:
  `applications/vscode-stack-launcher-open-folder.desktop`, `nautilus/scripts/Open with VS Code Stack Launcher` (0755), `kio/servicemenus/vscode-stack-launcher.desktop` (0755; the only service menu written, read by KF6 and KF5 >= 5.85, so no duplicate entry), `nemo/actions/vscode-stack-launcher.nemo_action`; then run `update-desktop-database <dataHome>/applications` if found on PATH (errors ignored). `Install()` prints each path as `Installed: <path>`; without graphical dialogs it prints `The folder context menu needs zenity or kdialog: not installed.`
- [ ] **Step 4: Run** the tests again — expect PASS; also `GOOS=linux .tmp/gotool/go/bin/go.exe vet ./...` clean.
- [ ] **Step 5: Commit** `feat(linux): folder context menu entries for file managers`.

### Task 2: macOS Finder Quick Action, docs

**Files:**
- Create: `internal/shortcut/quick_action_contents.go` (untagged, pure)
- Create: `internal/shortcut/quick_action_contents_test.go`
- Create: `internal/shortcut/quick_action_darwin.go` (`//go:build darwin`)
- Modify: `internal/shortcut/shortcut_darwin.go:22-37` (call the writer after the app bundle)
- Modify: `README.md` (Linux and macOS install sections, the "Right-click a folder" feature line at ~58, `--folder` row at ~160), `CHANGELOG.md` (Unreleased > Added), `website/index.html` (wherever the Windows-only context menu is described)

**Interfaces:**
- Consumes: `contextMenuTitle` (Task 1), `shellSingleQuoted`.
- Produces: `quickActionInfoPlist() string`, `quickActionDocument(executable string) string`, `installQuickAction(home, executable string) (string, error)`.

- [ ] **Step 1: Write the failing tests**:
  - `TestQuickActionInfoPlist`: contains `<string>runWorkflowAsService</string>`, `<string>public.folder</string>`, `<string>Open with VS Code Stack Launcher</string>`, `com.apple.finder`.
  - `TestQuickActionDocumentRunsLauncherWithFirstFolder`: contains `exec &apos;/Apps/it&apos;\&apos;&apos;s/vsl&apos; --folder &quot;$1&quot;` (shell-quoted, then XML-escaped with `encoding/xml` `EscapeText` semantics), `com.apple.RunShellScript`, `<key>inputMethod</key>` followed by `<integer>1</integer>`, `com.apple.Automator.servicesMenu`, `com.apple.Automator.fileSystemObject.folder`.
- [ ] **Step 2: Run** `go test ./internal/shortcut/ -run QuickAction` — expect FAIL.
- [ ] **Step 3: Implement.** `document.wflow`: take the key set of a known working single "Run Shell Script" Quick Action (Automator 2.10, `AMApplicationBuild`, one action with `ActionBundlePath` `/System/Library/Automator/Run Shell Script.action`, `ActionParameters` {`COMMAND_STRING`, `CheckedForUserDefaultShell` true, `inputMethod` 1, `shell` `/bin/sh`, `source` empty}, `workflowMetaData` {`serviceApplicationBundleID` `com.apple.finder`, `serviceInputTypeIdentifier` `com.apple.Automator.fileSystemObject.folder`, `serviceOutputTypeIdentifier` `com.apple.Automator.nothing`, `workflowTypeIdentifier` `com.apple.Automator.servicesMenu`}). `installQuickAction` writes `~/Library/Services/Open with VS Code Stack Launcher.workflow/Contents/{Info.plist,document.wflow}`, then runs `/System/Library/CoreServices/pbs -update` ignoring errors. `Install()` prints `Installed: <path>` and `Finder: right-click a folder > Quick Actions > Open with VS Code Stack Launcher`.
- [ ] **Step 4: Docs.** README: Linux section lists where the entry shows (Open With everywhere; Scripts submenu in Nautilus; Dolphin; Nemo) and the files to delete to remove them; macOS section: Quick Action, selected folders only, enable in System Settings > Extensions > Finder if hidden, file to delete to remove it. Feature line and `--folder` row no longer say Windows only. CHANGELOG one line. Website: same claim, no Windows-only wording.
- [ ] **Step 5: Run** `go test ./internal/shortcut/` and `GOOS=darwin go vet ./...` — expect PASS/clean.
- [ ] **Step 6: Commit** `feat(macos): Finder Quick Action to open a folder with the launcher`.
