//go:build windows

// Package platform 封装后台运行所需的 Windows 平台能力：
// 日志文件重定向、单实例互斥量、重复启动提示框。非 Windows 平台为空实现。
package platform

import (
	"os"
	"syscall"
	"unsafe"

	"ninego/log"
)

var (
	kernel32DLL = syscall.NewLazyDLL("kernel32.dll")
	user32DLL   = syscall.NewLazyDLL("user32.dll")

	procSetStdHandle = kernel32DLL.NewProc("SetStdHandle")
	procCreateMutexW = kernel32DLL.NewProc("CreateMutexW")
	procMessageBoxW  = user32DLL.NewProc("MessageBoxW")
)

const (
	stdOutputHandle = uintptr(0xFFFFFFF5) // (DWORD)-11
	stdErrorHandle  = uintptr(0xFFFFFFF4) // (DWORD)-12

	mbOK              = 0x00000000
	mbIconInformation = 0x00000040
	mbTopMost         = 0x00040000
)

// 进程生命周期内保持互斥量句柄有效，避免被回收
var singleInstanceHandle syscall.Handle

// RedirectOutputToFiles 把标准输出/标准错误重定向到文件（追加写入）。
// -H=windowsgui 的后台版本没有控制台，用它把日志照常写进 run.log / run.err.log，
// 同时通过 SetStdHandle 让 Go 运行时输出的 panic 堆栈也进入 run.err.log。
func RedirectOutputToFiles(stdoutPath, stderrPath string) (func(), bool) {
	out, err := os.OpenFile(stdoutPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, false
	}
	errf, err := os.OpenFile(stderrPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		out.Close()
		return nil, false
	}
	os.Stdout = out
	os.Stderr = errf
	procSetStdHandle.Call(stdOutputHandle, out.Fd())
	procSetStdHandle.Call(stdErrorHandle, errf.Fd())
	return func() {
		out.Close()
		errf.Close()
	}, true
}

// AcquireSingleInstance 用命名互斥量保证只有一个 XiaoBot 实例在运行。
// 返回 false 表示已有实例（例如开机自启已在运行，用户又双击了桌面快捷方式）。
func AcquireSingleInstance(name string) bool {
	ptr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return true
	}
	h, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(ptr)))
	if h == 0 {
		log.Println("创建单实例互斥量失败，继续启动:", callErr)
		return true
	}
	if callErr == syscall.ERROR_ALREADY_EXISTS {
		syscall.CloseHandle(syscall.Handle(h))
		return false
	}
	singleInstanceHandle = syscall.Handle(h)
	return true
}

// NotifyAlreadyRunning 弹出提示框，告诉用户程序已经在后台托盘运行。
func NotifyAlreadyRunning(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	procMessageBoxW.Call(0,
		uintptr(unsafe.Pointer(m)),
		uintptr(unsafe.Pointer(t)),
		mbOK|mbIconInformation|mbTopMost)
}
