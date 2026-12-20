//go:build !windows

package tray

// Options 托盘配置（非 Windows 平台为空实现）。
type Options struct {
	Title     string
	ConfigURL string
	ChatURL   string
	OnExit    func()
}

// Run 非 Windows 平台不显示托盘图标，直接返回。
func Run(opts Options) {
	_ = opts
}
