package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"

	"ninego/log"
	"xiaobot"
	"xiaobot/jsengine"
	"xiaobot/log/filelogger"
	"xiaobot/platform"
	"xiaobot/tray"
	"xiaobot/webui"
)

func display_banner() {
	fmt.Println("                                                                   ")
	fmt.Println("             o8o                       .o8                     .   ")
	fmt.Println("             `\"'                      \"888                   .o8   ")
	fmt.Println("oooo    ooo oooo   .oooo.    .ooooo.   888oooo.   .ooooo.  .o888oo ")
	fmt.Println(" `88b..8P'  `888  `P  )88b  d88' `88b  d88' `88b d88' `88b   888   ")
	fmt.Println("   Y888'     888   .oP\"888  888   888  888   888 888   888   888   ")
	fmt.Println(" .o8\"'88b    888  d8(  888  888   888  888   888 888   888   888 . ")
	fmt.Println("o88'   888o o888o `Y888\"\"8o `Y8bod8P'  `Y8bod8P' `Y8bod8P'   \"888\" ")
	fmt.Println("                                                                   ")
	fmt.Println("                              ~anxu~                               ")
	fmt.Println("                                                                   ")
}

// ensureWorkDir 以默认 config.json 启动时，如果当前目录找不到而程序目录里有，
// 就切换到程序目录，保证开机自启、桌面快捷方式、双击 exe 都能读到同目录的
// config.json、.mi.token 与 run.log。
func ensureWorkDir(cfgPath string) {
	if cfgPath != "config.json" {
		return
	}
	if _, err := os.Stat(cfgPath); err == nil {
		return
	}
	exeDir := xiaobot.GetExecutableDir()
	if exeDir == "" || exeDir == "." {
		return
	}
	if _, err := os.Stat(filepath.Join(exeDir, "config.json")); err == nil {
		_ = os.Chdir(exeDir)
	}
}

func main() {
	var sigch chan os.Signal

	cfgPath := flag.String("c", "config.json", "加载指定的config配置文件")
	debug := flag.String("d", "off", "日志文件记录 model: off(关闭)/info/warn/error/trace")
	trigger := flag.Bool("t", false, "启用监控触发模式（需<mac_monitor.sh>脚本配合）\n注意: 未指定-t参数时默认启用的是轮询模式")
	wAddr := flag.String("w", ":"+webui.WebPort, "指定web服务的端口号,格式为\"[IP:]端口\" (或用\"-\"横线关闭web服务)")
	cfgOpen := flag.Bool("config", false, "启动后进入config配置页面")
	webOpen := flag.Bool("webui", false, "启动后进入chat对话页面")
	console := flag.Bool("console", false, "把日志输出到控制台（默认输出追加到 run.log / run.err.log）")
	flag.Parse()

	// 设置东八区时区
	xiaobot.FixedZone()
	ensureWorkDir(*cfgPath)

	// 后台运行（-H=windowsgui）时没有控制台窗口，日志统一追加写入程序目录下的
	// run.log / run.err.log；加 -console 可改为输出到控制台。
	var logCleanup func()
	if !*console {
		if c, ok := platform.RedirectOutputToFiles("run.log", "run.err.log"); ok {
			logCleanup = c
		}
	}

	display_banner()

	// 单实例：开机自启已经在运行时，用户再双击桌面快捷方式不应启动第二个进程
	if !platform.AcquireSingleInstance(`Local\XiaoBot_SingleInstance`) {
		log.Println("检测到 XiaoBot 已在运行，本次启动直接退出")
		platform.NotifyAlreadyRunning("XiaoBot", "XiaoBot 已在后台运行，请在任务栏右下角的托盘区查看图标（右键可退出）。")
		log.Close()
		if logCleanup != nil {
			logCleanup()
		}
		return
	}

	// 统一的退出流程：托盘菜单“退出”与系统信号共用
	var exitOnce sync.Once
	gracefulExit := func(code int) {
		exitOnce.Do(func() {
			log.Println("正在退出 XiaoBot ...")
			if *wAddr != "-" {
				webui.ShutdownWebuiServer()
			}
			if err := jsengine.SaveStorageToFile(); err != nil {
				log.Println("save botdata error:", err)
			}
			log.Close()
			if logCleanup != nil {
				logCleanup()
			}
			os.Exit(code)
		})
	}

	defer func() {
		if err := jsengine.SaveStorageToFile(); err != nil {
			log.Println("save botdata error:", err)
		}
		if r := recover(); r != nil {
			log.Error("panic:", r)
			if sigch != nil {
				close(sigch)
			}
			log.Close()
			if logCleanup != nil {
				logCleanup()
			}
			os.Exit(1)
		}
	}()

	if *debug != "off" {
		//log.SetLogger(zap.NewZapSugaredLogger())
		log.SetLogger(filelogger.NewSplitFilesLogger())
		switch *debug {
		case "trace":
			log.SetLevel(log.LevelDebug)
		case "info":
			log.SetLevel(log.LevelInfo)
		case "warn":
			log.SetLevel(log.LevelWarn)
		case "error":
			log.SetLevel(log.LevelError)
		}
	}

	log.Println("加载配置文件:", *cfgPath)
	config, err := xiaobot.NewConfigFromFile(*cfgPath)
	if err != nil || (config.NeedSetup()) || *cfgOpen || *webOpen {
		if err != nil {
			log.Println("加载配置文件失败：", err)
		}
		if config.NeedSetup() || *cfgOpen {
			log.Println("进入配置服务,请打开Web页面去配置xiaobot参数...")
			webui.StartWebuiServer(config, *wAddr, 1)
		} else {
			webui.StartWebuiServer(config, *wAddr, 2)
		}
	} else if *wAddr != "-" {
		log.Println("启动配置服务,可打开Web页面去配置xiaobot参数...")
		webui.StartWebuiServer(config, *wAddr, 0)
	}
	if config.Verbose {
		log.SetLevel(log.LevelDebug)
	}

	if err := jsengine.LoadStorageFromFile(); err != nil {
		log.Println("load botdat error:", err)
	}

	bot := xiaobot.NewMiBot(config)
	if *wAddr != "-" {
		//更新config
		go func() {
			for {
				select {
				case <-webui.WebDone:
					if config.Verbose {
						log.SetLevel(log.LevelDebug)
					}
					if err := bot.InitAllData(); err != nil {
						panic(err)
					}
					log.Println("update config")
				}
			}
		}()
		//平滑退出服务
		go func() {
			sigch = make(chan os.Signal)
			signal.Notify(sigch, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGINT)
			<-sigch
			gracefulExit(0)
		}()
	}
	if err := bot.InitAllData(); err != nil {
		panic(err)
	}
	if *wAddr != "-" {
		// 任务栏托盘图标：右键菜单可打开配置页/对话页或退出程序
		trayHost := webui.WebAddr
		if trayHost == "" || trayHost == "0.0.0.0" {
			trayHost = "127.0.0.1"
		}
		baseURL := fmt.Sprintf("http://%s:%s", trayHost, webui.WebPort)
		go tray.Run(tray.Options{
			Title:     "XiaoBot · 小爱音箱 AI 助手",
			ConfigURL: baseURL + "/config",
			ChatURL:   baseURL + "/",
			OnExit:    func() { gracefulExit(0) },
		})
	}
	if *trigger {
		webui.RunChat(bot)
		if err = webui.Run(0); err != nil {
			panic(err)
		}
	} else {
		webui.RunChat(bot)
		if err := bot.Run(0xFFFF); err != nil {
			panic(err)
		}
	}
}
