//go:build windows

package ui

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

const folderBrowserTitle = "Choose the project folder"

var browseCallback = syscall.NewCallback(func(hwnd, message, lParam, data uintptr) uintptr {
	if message == bffmInitialized && data != 0 {
		sendMessage(hwnd, bffmSetSelectionW, 1, data)
	}
	return 0
})

func (w *launcherWindow) onBrowse() {
	startFolder := utf16(w.folderBrowserStart())
	displayName := make([]uint16, maxPath)
	info := browseInfo{
		hwndOwner:      w.hwnd,
		pszDisplayName: &displayName[0],
		lpszTitle:      utf16(folderBrowserTitle),
		ulFlags:        bifReturnOnlyFSDirs | bifNewDialogStyle | bifEditBox,
		lpfn:           browseCallback,
		lParam:         uintptr(unsafe.Pointer(startFolder)),
	}
	itemIDList, _, _ := procSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(startFolder)
	if itemIDList == 0 {
		return
	}
	defer procCoTaskMemFree.Call(itemIDList)
	if path, found := pathFromItemIDList(itemIDList); found {
		setText(w.folder, path)
	}
}

func (w *launcherWindow) folderBrowserStart() string {
	if folder := getText(w.folder); folder != "" {
		return folder
	}
	home, _ := os.UserHomeDir()
	return home
}

func pathFromItemIDList(itemIDList uintptr) (string, bool) {
	path := make([]uint16, longPathBufferLength)
	converted, _, _ := procSHGetPathFromIDListW.Call(itemIDList, uintptr(unsafe.Pointer(&path[0])))
	return syscall.UTF16ToString(path), converted != 0
}
