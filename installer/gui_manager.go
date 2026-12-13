package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	idBtnInstall       = 101
	idBtnRestore       = 102
	idBtnLaunchVencord = 103
	idBtnLaunchPhoenix = 104
	idChkRemovePhoenix = 105
	idLblStatus        = 106
	idLblLog           = 107
)

type managerState struct {
	hwnd             uintptr
	btnInstall       uintptr
	btnRestore       uintptr
	btnLaunchVencord uintptr
	btnLaunchPhoenix uintptr
	chkRemovePhoenix uintptr
	lblStatus        uintptr
	lblLog           uintptr

	bgBrush   uintptr
	cardBrush uintptr
	fontReg   uintptr
	fontBold  uintptr
	fontTitle uintptr
	busy      bool
	lastErr   string
	lastMsg   string
}

var mgr *managerState

func getManagerButtonStyle(id uint32) (btnStyle, bool) {
	switch id {
	case idBtnInstall:
		return btnStyle{
			Text:   "ErlikDiscord (Vencord + Phoenix) Kur / Güncelle",
			Bg:     rgb(88, 101, 242),
			BgDown: rgb(71, 82, 196),
			Fg:     rgb(255, 255, 255),
		}, true
	case idBtnRestore:
		return btnStyle{
			Text:   "Orijinal Temiz Discord'a Çevir (Tek Tık)",
			Bg:     rgb(218, 55, 60),
			BgDown: rgb(161, 40, 44),
			Fg:     rgb(255, 255, 255),
		}, true
	case idBtnLaunchVencord:
		return btnStyle{
			Text:   "ErlikDiscord (Vencord) Başlat",
			Bg:     rgb(56, 58, 64),
			BgDown: rgb(78, 80, 88),
			Border: rgb(78, 80, 88),
			Fg:     rgb(255, 255, 255),
		}, true
	case idBtnLaunchPhoenix:
		return btnStyle{
			Text:   "Discord Phoenix Başlat",
			Bg:     rgb(36, 128, 70),
			BgDown: rgb(26, 99, 52),
			Fg:     rgb(255, 255, 255),
		}, true
	}
	return btnStyle{}, false
}

func (m *managerState) refreshStatus(statusMsg string) {
	st := DetectStatus()
	discordText := "Bulunamadı"
	if st.DiscordFound {
		mode := "Orijinal Temiz Discord"
		if st.VencordInjected {
			mode = "ErlikDiscord (Vencord) Enjekte Edili"
		}
		discordText = fmt.Sprintf("%s (%s)", mode, st.DiscordBranch)
	}
	phoenixText := "Kurulu Değil (ErlikDiscord > Deneyimler > Phoenix üzerinden kurulabilir)"
	if st.PhoenixInstalled {
		ver := st.PhoenixVersion
		if ver == "" {
			ver = "yerel"
		}
		phoenixText = fmt.Sprintf("Kurulu (v%s)", ver)
	}

	full := fmt.Sprintf("Discord: %s\r\nPhoenix: %s", discordText, phoenixText)
	procSetWindowTextW.Call(m.lblStatus, uintptr(unsafe.Pointer(utf16Ptr(full))))
	if statusMsg != "" {
		procSetWindowTextW.Call(m.lblLog, uintptr(unsafe.Pointer(utf16Ptr(statusMsg))))
	}

	enablePhoenix := uintptr(0)
	if st.PhoenixInstalled && !m.busy {
		enablePhoenix = 1
	}
	enableNormal := uintptr(0)
	if !m.busy {
		enableNormal = 1
	}
	procEnableWindow.Call(m.btnInstall, enableNormal)
	procEnableWindow.Call(m.btnRestore, enableNormal)
	procEnableWindow.Call(m.btnLaunchVencord, enableNormal)
	procEnableWindow.Call(m.btnLaunchPhoenix, enablePhoenix)
}

func (m *managerState) runTask(label string, fn func() error) {
	if m.busy {
		return
	}
	m.busy = true
	m.refreshStatus(label)

	go func() {
		err := fn()
		if err != nil {
			m.lastErr = err.Error()
			m.lastMsg = ""
		} else {
			m.lastErr = ""
			m.lastMsg = "Tamamlandı: " + label
		}
		procPostMessageW.Call(m.hwnd, wmJobDone, 0, 0)
	}()
}

func managerWndProc(hwnd uintptr, uMsg uint32, wParam, lParam uintptr) uintptr {
	switch uMsg {
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		r := rect{0, 0, 560, 500}
		procFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), mgr.bgBrushOrFallback())

		procSetBkMode.Call(hdc, transparentBk)
		oldFont, _, _ := procSelectObject.Call(hdc, mgr.fontTitle)
		procSetTextColor.Call(hdc, rgb(242, 243, 245))
		titleR := rect{24, 20, 516, 52}
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(utf16Ptr("ErlikDiscord Manager"))), ^uintptr(0), uintptr(unsafe.Pointer(&titleR)), dtLeft|dtSingleLine)

		procSelectObject.Call(hdc, mgr.fontReg)
		procSetTextColor.Call(hdc, rgb(181, 186, 193))
		subR := rect{24, 52, 516, 74}
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(utf16Ptr("ErlikDiscord (Vencord), Discord Phoenix ve Orijinal Discord yöneticisi"))), ^uintptr(0), uintptr(unsafe.Pointer(&subR)), dtLeft|dtSingleLine)

		cardR := rect{24, 86, 516, 152}
		procFillRect.Call(hdc, uintptr(unsafe.Pointer(&cardR)), mgr.cardBrush)
		borderBrush, _, _ := procCreateSolidBrush.Call(rgb(63, 65, 71))
		procFrameRect.Call(hdc, uintptr(unsafe.Pointer(&cardR)), borderBrush)
		procDeleteObject.Call(borderBrush)

		procSelectObject.Call(hdc, oldFont)
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case wmCtlColorStat:
		hdc := wParam
		procSetBkMode.Call(hdc, transparentBk)
		if lParam == mgr.lblStatus {
			procSetTextColor.Call(hdc, rgb(235, 237, 239))
			return mgr.cardBrush
		}
		procSetTextColor.Call(hdc, rgb(181, 186, 193))
		return mgr.bgBrush

	case wmCtlColorBtn:
		hdc := wParam
		procSetBkMode.Call(hdc, transparentBk)
		procSetTextColor.Call(hdc, rgb(219, 222, 225))
		return mgr.bgBrush

	case wmDrawItem:
		dis := (*drawItemStruct)(unsafe.Pointer(lParam))
		if st, ok := getManagerButtonStyle(dis.CtlID); ok {
			drawStyledButton(dis, mgr.fontBold, st, 8)
			return 1
		}

	case wmCommand:
		id := uint32(wParam & 0xFFFF)
		switch id {
		case idBtnInstall:
			mgr.runTask("ErlikDiscord kuruluyor ve Discord başlatılıyor...", func() error {
				return InstallVencord(true)
			})
		case idBtnRestore:
			checked, _, _ := procSendMessageW.Call(mgr.chkRemovePhoenix, bmGetCheck, 0, 0)
			removePhoenix := checked == bstChecked
			mgr.runTask("Orijinal temiz Discord geri yükleniyor...", func() error {
				return RestoreCleanDiscord(removePhoenix, true)
			})
		case idBtnLaunchVencord:
			mgr.runTask("ErlikDiscord (Vencord) başlatılıyor...", func() error {
				return LaunchVencordDiscord()
			})
		case idBtnLaunchPhoenix:
			mgr.runTask("Discord Phoenix başlatılıyor...", func() error {
				return LaunchPhoenixWithTray(true)
			})
		}

	case wmJobDone:
		mgr.busy = false
		if mgr.lastErr != "" {
			mgr.refreshStatus("Hata: " + mgr.lastErr)
			messageBox(hwnd, "ErlikDiscord Manager", mgr.lastErr, 0x10)
		} else {
			mgr.refreshStatus(mgr.lastMsg)
		}
		return 0

	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(uMsg), wParam, lParam)
	return ret
}

func (m *managerState) bgBrushOrFallback() uintptr {
	if m != nil && m.bgBrush != 0 {
		return m.bgBrush
	}
	return 0
}

func runManagerGUI() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	setDPIAware()
	hInst := getHInstance()

	bgBrush, _, _ := procCreateSolidBrush.Call(rgb(30, 31, 34))
	cardBrush, _, _ := procCreateSolidBrush.Call(rgb(43, 45, 49))
	mgr = &managerState{
		bgBrush:   bgBrush,
		cardBrush: cardBrush,
		fontReg:   createUIFont(-15, false),
		fontBold:  createUIFont(-15, true),
		fontTitle: createUIFont(-22, true),
	}

	className := utf16Ptr("ErlikDiscordManagerClass")
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	icon, _, _ := procLoadIconW.Call(0, idiApplication)

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(managerWndProc),
		HInstance:     hInst,
		HIcon:         icon,
		HCursor:       cursor,
		HbrBackground: bgBrush,
		LpszClassName: className,
		HIconSm:       icon,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	winW, winH := int32(556), int32(470)
	scrW, _, _ := procGetSystemMetrics.Call(smCxScreen)
	scrH, _, _ := procGetSystemMetrics.Call(smCyScreen)
	posX := (int32(scrW) - winW) / 2
	posY := (int32(scrH) - winH) / 2

	style := uintptr(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox | wsVisible)
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr("ErlikDiscord Manager"))),
		style,
		uintptr(posX), uintptr(posY), uintptr(winW), uintptr(winH),
		0, 0, hInst, 0,
	)
	mgr.hwnd = hwnd
	enableDarkWindow(hwnd, true)

	createCtrl := func(cls, text string, st uint32, x, y, w, h int32, id uint32, font uintptr) uintptr {
		c, _, _ := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(utf16Ptr(cls))),
			uintptr(unsafe.Pointer(utf16Ptr(text))),
			uintptr(wsChild|wsVisible|st),
			uintptr(x), uintptr(y), uintptr(w), uintptr(h),
			hwnd, uintptr(id), hInst, 0,
		)
		procSendMessageW.Call(c, wmSetFont, font, 1)
		return c
	}

	mgr.lblStatus = createCtrl("STATIC", "", 0, 38, 98, 464, 44, idLblStatus, mgr.fontReg)
	mgr.btnInstall = createCtrl("BUTTON", "ErlikDiscord (Vencord + Phoenix) Kur / Güncelle", wsTabStop|bsOwnerDraw, 24, 170, 492, 46, idBtnInstall, mgr.fontBold)
	mgr.btnRestore = createCtrl("BUTTON", "Orijinal Temiz Discord'a Çevir (Tek Tık)", wsTabStop|bsOwnerDraw, 24, 228, 492, 46, idBtnRestore, mgr.fontBold)
	mgr.chkRemovePhoenix = createCtrl("BUTTON", "Temizlerken indirilen Phoenix klasörünü de sil", wsTabStop|bsAutoCheckBox, 26, 282, 490, 24, idChkRemovePhoenix, mgr.fontReg)
	mgr.btnLaunchVencord = createCtrl("BUTTON", "ErlikDiscord (Vencord) Başlat", wsTabStop|bsOwnerDraw, 24, 322, 238, 44, idBtnLaunchVencord, mgr.fontBold)
	mgr.btnLaunchPhoenix = createCtrl("BUTTON", "Discord Phoenix Başlat", wsTabStop|bsOwnerDraw, 278, 322, 238, 44, idBtnLaunchPhoenix, mgr.fontBold)
	mgr.lblLog = createCtrl("STATIC", "Hazır. Tek tıkla ErlikDiscord kurabilir veya orijinal Discord'a dönebilirsiniz.", 0, 24, 386, 492, 36, idLblLog, mgr.fontReg)

	mgr.refreshStatus("")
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
