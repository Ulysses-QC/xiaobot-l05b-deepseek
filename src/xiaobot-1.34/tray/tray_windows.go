//go:build windows

// Package tray 在 Windows 任务栏通知区域（系统托盘）放置一个图标：
// 右键弹出菜单（打开配置页面 / 打开 Web 对话 / 退出 XiaoBot），双击打开配置页面。
// 纯 syscall 调用 Win32 API 实现，不引入任何第三方依赖。
package tray

import (
	_ "embed"
	"encoding/binary"
	"runtime"
	"syscall"
	"unsafe"

	"ninego/log"
)

//go:embed xiaobot.ico
var iconData []byte

// Options 托盘配置。URL 为空时隐藏对应菜单项。
type Options struct {
	Title     string // 鼠标悬停在图标上时的提示文字
	ConfigURL string // 双击图标 / “打开配置页面”打开的地址
	ChatURL   string // “打开 Web 对话”打开的地址
	OnExit    func() // 用户选择“退出”后回调（托盘消息循环退出后调用，由调用方负责 os.Exit）
}

const (
	windowClass = "XiaoBotTrayWindow"
	windowTitle = "XiaoBot Tray"

	wmNull          = 0x0000
	wmClose         = 0x0010
	wmDestroy       = 0x0002
	wmCommand       = 0x0111
	wmTimer         = 0x0113
	wmContextMenu   = 0x007B
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmApp           = 0x8000

	wmTrayCallback = wmApp + 1
	timerRetryID   = 1

	nimAdd    = 0x00000000
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfString    = 0x00000000
	mfSeparator = 0x00000800

	tpmRightButton = 0x0002
	tpmRightAlign  = 0x0008
	tpmBottomAlign = 0x0020
	tpmReturnCmd   = 0x0100

	cmdOpenConfig = 1
	cmdOpenChat   = 2
	cmdExit       = 3

	idiApplication = 32512
	swShowNormal   = 1
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procLoadIconW              = user32.NewProc("LoadIconW")
	procCreateIconFromResource = user32.NewProc("CreateIconFromResourceEx")
	procDestroyIcon            = user32.NewProc("DestroyIcon")
	procCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	procAppendMenuW            = user32.NewProc("AppendMenuW")
	procTrackPopupMenuEx       = user32.NewProc("TrackPopupMenuEx")
	procDestroyMenu            = user32.NewProc("DestroyMenu")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	procSetTimer               = user32.NewProc("SetTimer")
	procKillTimer              = user32.NewProc("KillTimer")

	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	procShellExecuteW    = shell32.NewProc("ShellExecuteW")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

type point struct {
	x int32
	y int32
}

type winMsg struct {
	hwnd     syscall.Handle
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       point
	lPrivate uint32
}

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     syscall.Handle
	hIcon         syscall.Handle
	hCursor       syscall.Handle
	hbrBackground syscall.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       syscall.Handle
}

// notifyIconData 与 Win32 NOTIFYICONDATAW（x64）内存布局一致。
type notifyIconData struct {
	cbSize           uint32
	hWnd             syscall.Handle
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            syscall.Handle
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     syscall.Handle
}

type trayState struct {
	opts       Options
	title      string
	hwnd       syscall.Handle
	hIcon      syscall.Handle
	iconAdded  bool
	exiting    bool
	taskbarMsg uint32
	taskbarEvt string
}

var (
	st           trayState
	wndProcEntry = syscall.NewCallback(trayWndProc)
)

// Run 创建隐藏窗口、添加托盘图标并进入消息循环，直到用户选择“退出”。
// 应在独立 goroutine 中调用（内部会 LockOSThread）。
func Run(opts Options) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	st.opts = opts
	st.title = opts.Title
	if st.title == "" {
		st.title = "XiaoBot"
	}

	st.hIcon = loadIcon()

	hInstance, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString(windowClass)
	wc := wndClassExW{}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	wc.lpfnWndProc = wndProcEntry
	wc.hInstance = syscall.Handle(hInstance)
	wc.hIcon = st.hIcon
	wc.lpszClassName = className
	atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	runtime.KeepAlive(className)
	if atom == 0 {
		log.Println("托盘: 注册窗口类失败:", regErr)
		return
	}

	winT, _ := syscall.UTF16PtrFromString(windowTitle)
	hwnd, _, createErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(winT)),
		0, // 无样式，顶层但不可见的窗口，用于接收托盘与任务栏广播消息
		0, 0, 0, 0,
		0, 0,
		uintptr(hInstance),
		0,
	)
	runtime.KeepAlive(className)
	runtime.KeepAlive(winT)
	if hwnd == 0 {
		log.Println("托盘: 创建隐藏窗口失败:", createErr)
		return
	}
	st.hwnd = syscall.Handle(hwnd)

	evtName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	msgID, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(evtName)))
	runtime.KeepAlive(evtName)
	st.taskbarMsg = uint32(msgID)

	if st.addIcon() {
		log.Println("托盘图标已添加")
	} else {
		log.Println("托盘: 添加托盘图标失败，2 秒后重试")
		procSetTimer.Call(hwnd, timerRetryID, 2000, 0)
	}

	var m winMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	st.removeIcon()
	if st.hIcon != 0 {
		procDestroyIcon.Call(uintptr(st.hIcon))
		st.hIcon = 0
	}
	st.hwnd = 0
	if st.opts.OnExit != nil {
		st.opts.OnExit()
	}
}

// trayWndProc 必须只有 uintptr 参数，供 syscall.NewCallback 使用。
func trayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch uint32(msg) {
	case wmTrayCallback:
		switch uint32(lParam) & 0xFFFF {
		case wmLButtonDblClk:
			openURL(st.opts.ConfigURL)
		case wmRButtonUp, wmContextMenu:
			st.showMenu(hwnd)
		}
		return 0
	case wmCommand:
		st.handleCommand(uint32(wParam) & 0xFFFF)
		return 0
	case wmTimer:
		if wParam == timerRetryID {
			if st.addIcon() {
				procKillTimer.Call(hwnd, timerRetryID)
				log.Println("托盘图标已添加")
			}
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		st.removeIcon()
		procPostQuitMessage.Call(0)
		return 0
	default:
		if st.taskbarMsg != 0 && uint32(msg) == st.taskbarMsg {
			// 资源管理器（explorer.exe）重启后任务栏会重建，需要重新添加图标
			log.Println("托盘: 任务栏已重建，重新添加托盘图标")
			st.iconAdded = false
			if !st.addIcon() {
				procSetTimer.Call(hwnd, timerRetryID, 2000, 0)
			}
			return 0
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

func (s *trayState) showMenu(hwnd uintptr) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	hasWeb := false
	if s.opts.ConfigURL != "" {
		appendMenu(menu, cmdOpenConfig, "打开配置页面")
		hasWeb = true
	}
	if s.opts.ChatURL != "" {
		appendMenu(menu, cmdOpenChat, "打开 Web 对话")
		hasWeb = true
	}
	if hasWeb {
		procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	}
	appendMenu(menu, cmdExit, "退出 XiaoBot")

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)
	cmd, _, _ := procTrackPopupMenuEx.Call(
		menu,
		tpmRightButton|tpmRightAlign|tpmBottomAlign|tpmReturnCmd,
		uintptr(pt.x), uintptr(pt.y),
		hwnd, 0,
	)
	// 托盘菜单的经典收尾：让菜单正确消失，否则点击别处菜单不关闭
	procPostMessageW.Call(hwnd, wmNull, 0, 0)
	s.handleCommand(uint32(cmd))
}

func (s *trayState) handleCommand(id uint32) {
	switch id {
	case cmdOpenConfig:
		openURL(s.opts.ConfigURL)
	case cmdOpenChat:
		openURL(s.opts.ChatURL)
	case cmdExit:
		s.exit()
	}
}

func (s *trayState) exit() {
	if s.exiting {
		return
	}
	s.exiting = true
	log.Println("托盘菜单: 用户选择退出 XiaoBot")
	if s.hwnd != 0 {
		procDestroyWindow.Call(uintptr(s.hwnd))
	}
}

func (s *trayState) addIcon() bool {
	if s.hwnd == 0 || s.hIcon == 0 {
		return false
	}
	nid := notifyIconData{
		cbSize:           uint32(unsafe.Sizeof(notifyIconData{})),
		hWnd:             s.hwnd,
		uID:              1,
		uFlags:           nifMessage | nifIcon | nifTip,
		uCallbackMessage: wmTrayCallback,
		hIcon:            s.hIcon,
	}
	copyTip(nid.szTip[:], s.title)
	r, _, _ := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	if r == 0 {
		return false
	}
	s.iconAdded = true
	return true
}

func (s *trayState) removeIcon() {
	if s.hwnd == 0 || !s.iconAdded {
		return
	}
	nid := notifyIconData{
		cbSize: uint32(unsafe.Sizeof(notifyIconData{})),
		hWnd:   s.hwnd,
		uID:    1,
	}
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	s.iconAdded = false
}

// loadIcon 优先使用内嵌的 xiaobot.ico（多尺寸 PNG 压缩 ICO），失败则退回系统默认图标。
func loadIcon() syscall.Handle {
	if h := iconFromICO(iconData); h != 0 {
		log.Println("托盘: 已加载内嵌图标")
		return h
	}
	h, _, _ := procLoadIconW.Call(0, idiApplication)
	log.Println("托盘: 内嵌图标加载失败，使用系统默认图标")
	return syscall.Handle(h)
}

func iconFromICO(data []byte) syscall.Handle {
	// ICONDIR: reserved(2) type(2)=1 count(2)
	if len(data) < 6 || data[0] != 0 || data[1] != 0 || data[2] != 1 || data[3] != 0 {
		return 0
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	bestImg, bestSize, bestScore := -1, 0, 1<<30
	for i := 0; i < count; i++ {
		off := 6 + i*16
		if off+16 > len(data) {
			break
		}
		w := int(data[off])
		if w == 0 {
			w = 256
		}
		size := int(binary.LittleEndian.Uint32(data[off+8:]))
		imgOff := int(binary.LittleEndian.Uint32(data[off+12:]))
		if size <= 0 || imgOff+size > len(data) {
			continue
		}
		// 托盘小图标最终显示为 16/20/24px，取最接近 32x32 的清晰版本交给系统缩放
		score := w - 32
		if score < 0 {
			score = -score
		}
		if score < bestScore {
			bestScore = score
			bestImg = imgOff
			bestSize = size
		}
	}
	if bestImg < 0 {
		return 0
	}
	h, _, _ := procCreateIconFromResource.Call(
		uintptr(unsafe.Pointer(&data[bestImg])),
		uintptr(bestSize),
		1,          // fIcon = TRUE
		0x00030000, // dwVer = 3
		0, 0,       // 使用资源自身尺寸
		0,
	)
	return syscall.Handle(h)
}

func appendMenu(menu uintptr, id uintptr, text string) {
	t, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	procAppendMenuW.Call(menu, mfString, id, uintptr(unsafe.Pointer(t)))
	runtime.KeepAlive(t)
}

func copyTip(dst []uint16, s string) {
	u, err := syscall.UTF16FromString(s)
	if err != nil {
		u = []uint16{0}
	}
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

func openURL(u string) {
	if u == "" {
		return
	}
	verb, _ := syscall.UTF16PtrFromString("open")
	target, _ := syscall.UTF16PtrFromString(u)
	procShellExecuteW.Call(0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(target)),
		0, 0, swShowNormal)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(target)
}
