package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

const (
	idPromptVencord = 301
	idPromptClean   = 302
	idPromptCancel  = 303
)

type switchPromptState struct {
	hwnd      uintptr
	bgBrush   uintptr
	fontReg   uintptr
	fontBold  uintptr
	fontTitle uintptr
	busy      bool
}

var swPrompt *switchPromptState

func getSwitchPromptStyle(id uint32) (btnStyle, bool) {
	switch id {
	case idPromptVencord:
		return btnStyle{
			Text:   "ErlikDiscord (Vencord)'a Geç",
			Bg:     rgb(88, 101, 242),
			BgDown: rgb(71, 82, 196),
			Fg:     rgb(255, 255, 255),
		}, true
	case idPromptClean:
		return btnStyle{
			Text:   "Orijinal Temiz Discord'a Geç",
			Bg:     rgb(36, 128, 70),
			BgDown: rgb(26, 99, 52),
			Fg:     rgb(255, 255, 255),
		}, true
	case idPromptCancel:
		return btnStyle{
			Text:   "Vazgeç",
			Bg:     rgb(56, 58, 64),
			BgDown: rgb(78, 80, 88),
			Border: rgb(78, 80, 88),
			Fg:     rgb(255, 255, 255),
		}, true
	}
	return btnStyle{}, false
}

func switchPromptWndProc(hwnd uintptr, uMsg uint32, wParam, lParam uintptr) uintptr {
	switch uMsg {
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		r := rect{0, 0, 440, 270}
		procFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), swPrompt.bgBrush)

		procSetBkMode.Call(hdc, transparentBk)
		oldFont, _, _ := procSelectObject.Call(hdc, swPrompt.fontTitle)
		procSetTextColor.Call(hdc, rgb(242, 243, 245))
		tR := rect{24, 20, 400, 50}
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(utf16Ptr("Phoenix'ten Geri Geçiş"))), ^uintptr(0), uintptr(unsafe.Pointer(&tR)), dtLeft|dtSingleLine)

		procSelectObject.Call(hdc, swPrompt.fontReg)
		procSetTextColor.Call(hdc, rgb(181, 186, 193))
		sR := rect{24, 54, 400, 76}
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(utf16Ptr("Hangi Discord istemcisine dönmek istersiniz?"))), ^uintptr(0), uintptr(unsafe.Pointer(&sR)), dtLeft|dtSingleLine)

		procSelectObject.Call(hdc, oldFont)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case wmDrawItem:
		dis := (*drawItemStruct)(unsafe.Pointer(lParam))
		if st, ok := getSwitchPromptStyle(dis.CtlID); ok {
			drawStyledButton(dis, swPrompt.fontBold, st, 8)
			return 1
		}

	case wmCommand:
		if swPrompt.busy {
			return 0
		}
		id := uint32(wParam & 0xFFFF)
		switch id {
		case idPromptVencord:
			swPrompt.busy = true
			go func() {
				if err := LaunchVencordDiscord(); err != nil {
					messageBox(hwnd, "ErlikDiscord", err.Error(), 0x10)
				}
				procPostMessageW.Call(hwnd, wmCloseApp, 0, 0)
			}()
		case idPromptClean:
			swPrompt.busy = true
			go func() {
				if err := RestoreCleanDiscord(false, true); err != nil {
					messageBox(hwnd, "ErlikDiscord", err.Error(), 0x10)
				}
				procPostMessageW.Call(hwnd, wmCloseApp, 0, 0)
			}()
		case idPromptCancel:
			procDestroyWindow.Call(hwnd)
		}
		return 0

	case wmCloseApp, wmClose:
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(uMsg), wParam, lParam)
	return ret
}

func runSwitchPrompt() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	setDPIAware()
	hInst := getHInstance()

	bgBrush, _, _ := procCreateSolidBrush.Call(rgb(30, 31, 34))
	swPrompt = &switchPromptState{
		bgBrush:   bgBrush,
		fontReg:   createUIFont(-14, false),
		fontBold:  createUIFont(-14, true),
		fontTitle: createUIFont(-20, true),
	}

	className := utf16Ptr("ErlikDiscordSwitchPromptClass")
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	icon, _, _ := procLoadIconW.Call(0, idiApplication)

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(switchPromptWndProc),
		HInstance:     hInst,
		HIcon:         icon,
		HCursor:       cursor,
		HbrBackground: bgBrush,
		LpszClassName: className,
		HIconSm:       icon,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	winW, winH := int32(436), int32(276)
	scrW, _, _ := procGetSystemMetrics.Call(smCxScreen)
	scrH, _, _ := procGetSystemMetrics.Call(smCyScreen)
	posX := (int32(scrW) - winW) / 2
	posY := (int32(scrH) - winH) / 2

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr("ErlikDiscord — Geçiş Seçimi"))),
		wsOverlapped|wsCaption|wsSysMenu|wsVisible,
		uintptr(posX), uintptr(posY), uintptr(winW), uintptr(winH),
		0, 0, hInst, 0,
	)
	swPrompt.hwnd = hwnd
	enableDarkWindow(hwnd, true)

	createBtn := func(text string, x, y, w, h int32, id uint32) {
		c, _, _ := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(utf16Ptr("BUTTON"))),
			uintptr(unsafe.Pointer(utf16Ptr(text))),
			uintptr(wsChild|wsVisible|wsTabStop|bsOwnerDraw),
			uintptr(x), uintptr(y), uintptr(w), uintptr(h),
			hwnd, uintptr(id), hInst, 0,
		)
		procSendMessageW.Call(c, wmSetFont, swPrompt.fontBold, 1)
	}

	createBtn("ErlikDiscord (Vencord)'a Geç", 24, 92, 372, 42, idPromptVencord)
	createBtn("Orijinal Temiz Discord'a Geç", 24, 144, 372, 42, idPromptClean)
	createBtn("Vazgeç", 24, 196, 372, 36, idPromptCancel)

	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 || int32(r) == -1 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
