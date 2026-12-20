//go:build !windows

// Package platform 封装后台运行所需的 Windows 平台能力（非 Windows 平台为空实现）。
package platform

// RedirectOutputToFiles 非 Windows 平台不做重定向。
func RedirectOutputToFiles(stdoutPath, stderrPath string) (func(), bool) {
	return nil, false
}

// AcquireSingleInstance 非 Windows 平台不做单实例限制。
func AcquireSingleInstance(name string) bool {
	return true
}

// NotifyAlreadyRunning 非 Windows 平台无提示框。
func NotifyAlreadyRunning(title, text string) {}
