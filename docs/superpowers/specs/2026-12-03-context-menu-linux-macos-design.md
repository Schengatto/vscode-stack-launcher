# Context menu on Linux and macOS: design

Task: VSL-13. Date: 2026-12-03.

## Intent

Windows already has **Open with VS Code Stack Launcher** in the Explorer and desktop context menu
(VSL-11, NSIS installer). The user wants the same right-click entry on Linux, and on macOS where
possible: right-click a folder, the launcher opens with that folder selected, the user only picks
the stack/profile.

## Goals

- `--install` on Linux adds a right-click entry for folders in the common file managers.
- `--install` on macOS adds a Finder Quick Action for folders.
- Every entry runs `<executable> --folder <path>` (the flag already exists, VSL-11).

## Non-goals

- No uninstall command (none exists on Linux/macOS today; the README lists the files to delete).
- No Thunar (custom actions live in a shared `uca.xml` that we would have to merge-edit) and no Caja.
- No top-level Finder menu item: macOS allows third-party entries only through Services/Quick
  Actions or a Finder Sync extension (signed, notarized app extension: rejected).

## Anti-goals

- An entry that opens nothing. On Linux without zenity/kdialog the launcher needs a terminal, so
  the file manager entries are not written there; `--install` says why.
- Touching files owned by the user or by other apps (no edits to shared config files).

## Approaches

1. **Generic "Open With" only** (`.desktop` with `MimeType=inode/directory`): works in every
   XDG file manager, but the entry hides in the "Open With" submenu. Too hidden alone.
2. **Per file manager integrations + generic Open With** (chosen): Nautilus script, Dolphin
   service menu (kio/servicemenus only), Nemo action, plus the generic Open With entry for every
   other file manager. Small, static files under the user's data dir; no shared files edited.
3. **Nautilus Python extension** (`nautilus-python`) for a top-level GNOME item: needs an extra
   distro package and differs by Nautilus version. Rejected.

macOS: Automator Quick Action bundle in `~/Library/Services` (only option without a signed
app extension), then `/System/Library/CoreServices/pbs -update` to refresh the Services cache
(failure ignored).

## Design

Linux (`internal/shortcut`, build tag `!windows && !darwin`), written by `Install()` after the
existing `.desktop` entry, only when `ui.HasGraphicalDialogs()`:

| File | Where it shows |
|------|----------------|
| `$XDG_DATA_HOME/applications/vscode-stack-launcher-open-folder.desktop` (`NoDisplay=true`, `MimeType=inode/directory;`, `Exec="<exe>" --folder %f`) | "Open With" in every XDG file manager |
| `$XDG_DATA_HOME/nautilus/scripts/Open with VS Code Stack Launcher` (0755 sh script; first argument or `$PWD`) | Nautilus: right-click > Scripts (selection and background) |
| `$XDG_DATA_HOME/kio/servicemenus/vscode-stack-launcher.desktop` (0755; the only service menu written, read by KF6 and KF5 >= 5.85, so no duplicate entry) | Dolphin: right-click (folder and background) |
| `$XDG_DATA_HOME/nemo/actions/vscode-stack-launcher.nemo_action` | Nemo: right-click on folders |

macOS (`darwin`): `~/Library/Services/Open with VS Code Stack Launcher.workflow` with
`Contents/Info.plist` (`NSServices`, `NSSendFileTypes = public.folder`, menu item title
"Open with VS Code Stack Launcher") and `Contents/document.wflow` (one "Run Shell Script" action,
input as arguments, `exec '<exe>' --folder "$1"`). Shows in Finder right-click > Quick Actions
(or Services) for selected folders. Finder background clicks get no Quick Action (macOS limit).

File contents are pure functions in untagged files (like `app_bundle_contents.go`) so the unit
tests run on every OS. Paths with quotes go through `shellSingleQuoted` in scripts and desktop
entry quoting rules in `Exec`.

## Left to the builder

- Exact `document.wflow` keys: start from a known working single "Run Shell Script" Quick Action.
- File split so every logic file stays under 180 lines.
