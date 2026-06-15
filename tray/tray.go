package tray

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"ipreport/config"
	"ipreport/icon"
	"ipreport/ip"
	"ipreport/reporter"
	"ipreport/startup"

	"github.com/getlantern/systray"
)

// Run starts the system tray and blocks until exit.
func Run() {
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetTitle("IP Report")
	systray.SetIcon(icon.PNG())
	systray.SetTooltip("IP 上报程序运行中")

	// Menu items (order matters — first added = first shown).
	mStatus := systray.AddMenuItem("状态: 初始化中...", "")
	mStatus.Disable()

	mLastIP := systray.AddMenuItem("当前 IP: --", "")
	mLastIP.Disable()

	systray.AddSeparator()

	mRefresh := systray.AddMenuItem("立即上报", "立即获取外网 IP 并上报")

	mAutoStart := systray.AddMenuItem("开机启动", "勾选以开机自动运行")
	if startup.IsEnabled() {
		mAutoStart.Check()
	}

	mSettings := systray.AddMenuItem("编辑配置", "用记事本打开配置文件")

	systray.AddSeparator()

	mQuit := systray.AddMenuItem("退出", "退出程序")

	// Load config
	cfgPath := resolveConfigPath()
	log.Printf("[ipreport] config path: %s", cfgPath)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Printf("[ipreport] config load error: %v", err)
		mStatus.SetTitle("状态: 配置加载失败")
		return
	}
	defer cfg.Stop()

	var (
		lastReportedIP string
		lastHeartbeat  time.Time
		mu             sync.Mutex
	)

	// Do immediate report on startup.
	doReport(cfg, mStatus, mLastIP, &lastReportedIP, &lastHeartbeat, &mu)

	// Timer for periodic check.
	reportTicker := time.NewTicker(time.Duration(cfg.ReportIntervalSec()) * time.Second)
	defer reportTicker.Stop()

	// Config reload callback.
	cfg.OnReload(func() {
		// Update ticker rate on config change.
		reportTicker.Reset(time.Duration(cfg.ReportIntervalSec()) * time.Second)
	})

	go func() {
		for {
			select {
			case <-mRefresh.ClickedCh:
				log.Println("[ipreport] manual refresh triggered")
				doReport(cfg, mStatus, mLastIP, &lastReportedIP, &lastHeartbeat, &mu)

			case <-mAutoStart.ClickedCh:
				toggleAutoStart(mAutoStart)

			case <-mSettings.ClickedCh:
				openConfigEditor(cfg.Path())

			case <-mQuit.ClickedCh:
				systray.Quit()
				return

			case <-reportTicker.C:
				doReport(cfg, mStatus, mLastIP, &lastReportedIP, &lastHeartbeat, &mu)
			}
		}
	}()
}

func onExit() {
	os.Exit(0)
}

func doReport(cfg *config.Config, mStatus, mLastIP *systray.MenuItem, lastReportedIP *string, lastHeartbeat *time.Time, mu *sync.Mutex) {
	mStatus.SetTitle("状态: 检测中...")

	publicIP, err := ip.GetPublic()
	if err != nil {
		log.Printf("[ipreport] get ip error: %v", err)
		mStatus.SetTitle(fmt.Sprintf("状态: 检测失败 (%s)", time.Now().Format("15:04:05")))
		return
	}
	mLastIP.SetTitle(fmt.Sprintf("当前 IP: %s", publicIP))

	mu.Lock()
	defer mu.Unlock()

	// Only report on change or heartbeat timeout.
	shouldReport := publicIP != *lastReportedIP ||
		time.Since(*lastHeartbeat) > time.Duration(cfg.HeartbeatIntervalSec())*time.Second

	if !shouldReport {
		mStatus.SetTitle(fmt.Sprintf("状态: 运行中 (%s)", time.Now().Format("15:04:05")))
		return
	}

	reportedIP, _, err := reporter.Report(cfg.ServerURLVal(), cfg.ClientNameVal(), publicIP)
	if err != nil {
		log.Printf("[ipreport] report error: %v", err)
		mStatus.SetTitle(fmt.Sprintf("状态: 上报失败 (%s)", time.Now().Format("15:04:05")))
		return
	}

	*lastReportedIP = reportedIP
	*lastHeartbeat = time.Now()
	mStatus.SetTitle(fmt.Sprintf("状态: 运行中 (%s)", time.Now().Format("15:04:05")))
}

func toggleAutoStart(item *systray.MenuItem) {
	if item.Checked() {
		if err := startup.Disable(); err != nil {
			log.Printf("[ipreport] disable autostart error: %v", err)
			return
		}
		item.Uncheck()
		log.Println("[ipreport] autostart disabled")
	} else {
		if err := startup.Enable(); err != nil {
			log.Printf("[ipreport] enable autostart error: %v", err)
			return
		}
		item.Check()
		log.Println("[ipreport] autostart enabled")
	}
}

func openConfigEditor(cfgPath string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("notepad.exe", cfgPath).Start()
	case "darwin":
		exec.Command("open", "-t", cfgPath).Start()
	case "linux":
		exec.Command("xdg-open", cfgPath).Start()
	}
}

func resolveConfigPath() string {
	// Prefer config.yaml next to the executable.
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exe)
		candidate := filepath.Join(dir, "config.yaml")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	// Fallback to CWD.
	return "config.yaml"
}
