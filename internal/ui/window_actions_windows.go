//go:build windows

package ui

import (
	"os/exec"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/launcher"
)

func (w *launcherWindow) selectedStack() *config.Stack {
	index := int32(sendMessage(w.list, lbGetCurSel, 0, 0))
	if index < 0 || int(index) >= len(w.cfg.Stacks) {
		return nil
	}
	return w.cfg.Stacks[index]
}

func (w *launcherWindow) onSelect() {
	if stack := w.selectedStack(); stack != nil {
		setText(w.folder, launcher.LastFolder(stack))
	}
}

func (w *launcherWindow) setBusy(busy bool) {
	w.busy = busy
	for _, control := range []uintptr{w.list, w.folder, w.browse, w.sync, w.open, w.custom} {
		enable(control, !busy)
	}
}

func (w *launcherWindow) onOpen() {
	if w.busy {
		return
	}
	stack := w.selectedStack()
	if stack == nil {
		setText(w.status, "Pick a stack first.")
		return
	}
	forceSync := sendMessage(w.sync, bmGetCheck, 0, 0) == bstChecked
	plan, err := launcher.NewPlan(w.cfg, stack, getText(w.folder), forceSync)
	if err != nil {
		messageBox(w.hwnd, err.Error(), mbOK|mbIconError)
		return
	}
	if plan.NeedsInstall {
		w.installInBackground(plan)
		return
	}
	w.openVSCode(plan)
}

func (w *launcherWindow) installInBackground(plan *launcher.Plan) {
	w.setBusy(true)
	w.pending = plan
	setText(w.status, plan.InstallMessage())
	go func() {
		w.installCh <- plan.Install()
		procPostMessageW.Call(w.hwnd, wmInstDone, 0, 0)
	}()
}

func (w *launcherWindow) onInstallDone() {
	err := <-w.installCh
	w.setBusy(false)
	if err != nil {
		setText(w.status, "The extensions could not be installed.")
		messageBox(w.hwnd, err.Error(), mbOK|mbIconError)
		return
	}
	w.openVSCode(w.pending)
}

func (w *launcherWindow) openVSCode(plan *launcher.Plan) {
	setText(w.status, "Opening VS Code...")
	if err := plan.Open(); err != nil {
		messageBox(w.hwnd, "Could not start VS Code: "+err.Error(), mbOK|mbIconError)
		return
	}
	procDestroyWindow.Call(w.hwnd)
}

func (w *launcherWindow) onCustomize() {
	path, err := config.EnsureUserConfig()
	if err != nil {
		messageBox(w.hwnd, "Could not create stacks.conf: "+err.Error(), mbOK|mbIconError)
		return
	}
	if err := exec.Command("notepad.exe", path).Start(); err != nil {
		messageBox(w.hwnd, "Open this file to customize your stacks:\n"+path, mbOK|mbIconInfo)
		return
	}
	setText(w.status, "Edit and save stacks.conf, then reopen the launcher to see your changes.")
}
