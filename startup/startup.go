package startup

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Enable configures the app to start on login.
func Enable() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("get executable path: %w", err)
	}
	switch runtime.GOOS {
	case "windows":
		return enableWindows(exe)
	case "darwin":
		return enableDarwin(exe)
	case "linux":
		return enableLinux(exe)
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// Disable removes the app from login startup.
func Disable() error {
	switch runtime.GOOS {
	case "windows":
		return disableWindows()
	case "darwin":
		return disableDarwin()
	case "linux":
		return disableLinux()
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// IsEnabled checks whether the app starts on login.
func IsEnabled() bool {
	switch runtime.GOOS {
	case "windows":
		return isEnabledWindows()
	case "darwin":
		return isEnabledDarwin()
	case "linux":
		return isEnabledLinux()
	default:
		return false
	}
}

// --- Windows ---

func shortcutPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "AppData", "Roaming", "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "ipreport.lnk"), nil
}

func enableWindows(exePath string) error {
	sp, err := shortcutPath()
	if err != nil {
		return err
	}
	// Create VBS script to make shortcut since we can't use shell COM from Go easily.
	vbs := fmt.Sprintf(
		`Set ws = WScript.CreateObject("WScript.Shell")
Set sc = ws.CreateShortcut("%s")
sc.TargetPath = "%s"
sc.WorkingDirectory = "%s"
sc.WindowStyle = 7
sc.Save`,
		sp, exePath, filepath.Dir(exePath),
	)
	tmp := filepath.Join(os.TempDir(), "ipreport_shortcut.vbs")
	if err := os.WriteFile(tmp, []byte(vbs), 0644); err != nil {
		return err
	}
	defer os.Remove(tmp)
	return exec.Command("wscript.exe", "//NoLogo", tmp).Run()
}

func disableWindows() error {
	sp, err := shortcutPath()
	if err != nil {
		return err
	}
	os.Remove(sp)
	return nil
}

func isEnabledWindows() bool {
	sp, err := shortcutPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(sp)
	return err == nil
}

// --- macOS ---

func plistPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", "com.ipreport.agent.plist")
}

func enableDarwin(exePath string) error {
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
  "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.ipreport.agent</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <false/>
</dict>
</plist>`, exePath)
	return os.WriteFile(plistPath(), []byte(plist), 0644)
}

func disableDarwin() error {
	return os.Remove(plistPath())
}

func isEnabledDarwin() bool {
	_, err := os.Stat(plistPath())
	return err == nil
}

// --- Linux ---

func desktopFilePath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "autostart", "ipreport.desktop")
}

func enableLinux(exePath string) error {
	dir := filepath.Dir(desktopFilePath())
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	desktop := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=IP Report
Exec=%s
X-GNOME-Autostart-enabled=true
NoDisplay=true
`, exePath)
	return os.WriteFile(desktopFilePath(), []byte(desktop), 0644)
}

func disableLinux() error {
	return os.Remove(desktopFilePath())
}

func isEnabledLinux() bool {
	_, err := os.Stat(desktopFilePath())
	return err == nil
}
