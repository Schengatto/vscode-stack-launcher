package shortcut

import "testing"

func TestQuickActionInfoPlist(t *testing.T) {
	requireContains(t, quickActionInfoPlist(),
		"<string>runWorkflowAsService</string>",
		"<string>public.folder</string>",
		"<string>Open with VS Code Stack Launcher</string>",
		"com.apple.finder",
	)
}

func TestQuickActionDocumentRunsLauncherWithFirstFolder(t *testing.T) {
	requireContains(t, quickActionDocument("/Apps/it's/vsl"),
		`exec &apos;/Apps/it&apos;\&apos;&apos;s/vsl&apos; --folder &quot;$1&quot;`,
		"com.apple.RunShellScript",
		"<key>inputMethod</key>\n\t\t\t\t\t<integer>1</integer>",
		"com.apple.Automator.servicesMenu",
		"com.apple.Automator.fileSystemObject.folder",
	)
}

func TestQuickActionDocumentEscapesMarkupInExecutablePath(t *testing.T) {
	requireContains(t, quickActionDocument("/Apps/a&b<c>/vsl"), `&apos;/Apps/a&amp;b&lt;c&gt;/vsl&apos;`)
}
