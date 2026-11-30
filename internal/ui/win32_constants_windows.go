//go:build windows

package ui

const (
	wsOverlapped   = 0x00000000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsMinimizeBox  = 0x00020000
	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsTabStop      = 0x00010000
	wsGroup        = 0x00020000
	wsVScroll      = 0x00200000
	wsExClientEdge = 0x00000200

	lbsNotify           = 0x0001
	lbsNoIntegralHeight = 0x0100
	esAutoHScroll       = 0x0080
	bsPushButton        = 0x0000
	bsDefPushButton     = 0x0001
	bsAutoCheckBox      = 0x0003
	ssLeft              = 0x0000

	wmDestroy  = 0x0002
	wmClose    = 0x0010
	wmSetFont  = 0x0030
	wmCommand  = 0x0111
	wmApp      = 0x8000
	wmInstDone = wmApp + 1

	lbAddString  = 0x0180
	lbSetCurSel  = 0x0186
	lbGetCurSel  = 0x0188
	lbnSelChange = 1
	lbnDblClk    = 2
	bnClicked    = 0
	bmGetCheck   = 0x00F0
	bstChecked   = 1

	idOK        = 1
	idCancel    = 2
	idList      = 100
	idFolder    = 101
	idBrowse    = 102
	idSync      = 103
	idStatus    = 104
	idCustomize = 105

	swShow       = 5
	colorBtnFace = 15
	idcArrow     = 32512
	idiApp       = 32512
	logPixelsY   = 90
	smCxScreen   = 0
	smCyScreen   = 1

	fwNormal         = 400
	defaultCharset   = 1
	cleartypeQuality = 5

	mbOK            = 0x00000000
	mbIconError     = 0x00000010
	mbIconInfo      = 0x00000040
	mbSetForeground = 0x00010000

	bifReturnOnlyFSDirs = 0x0001
	bifEditBox          = 0x0010
	bifNewDialogStyle   = 0x0040
	bffmInitialized     = 1
	bffmSetSelectionW   = 0x0400 + 103

	iccStandardClasses      = 0x00004000
	coinitApartmentThreaded = 0x2
	invalidHandleValue      = ^uintptr(0)
	maxPath                 = 260
	longPathBufferLength    = 1024
)
