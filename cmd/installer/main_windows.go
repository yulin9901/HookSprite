//go:build windows

package main

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

//go:embed payload/*
var payload embed.FS

const version = "1.0.0"

func main() {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return
	}
	installDir := filepath.Join(local, "Programs", "Hook Reminder")
	_ = requestQuit()
	_ = os.MkdirAll(installDir, 0o755)
	for _, name := range []string{"HookReminder.exe", "Uninstall.exe"} {
		data, err := payload.ReadFile("payload/" + name)
		if err != nil {
			message("安装失败", err.Error())
			return
		}
		target := filepath.Join(installDir, name)
		tmp := target + ".new"
		if err = os.WriteFile(tmp, data, 0o755); err != nil {
			message("安装失败", err.Error())
			return
		}
		_ = os.Remove(target)
		if err = os.Rename(tmp, target); err != nil {
			message("安装失败", err.Error())
			return
		}
	}
	appPath := filepath.Join(installDir, "HookReminder.exe")
	uninstallPath := filepath.Join(installDir, "Uninstall.exe")
	createShortcuts(appPath)
	registerToastAppID(appPath)
	registerUninstall(appPath, uninstallPath)
	configureFirewall(appPath)
	cmd := exec.Command(appPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Start()
	message("安装完成", "Hook Reminder 已安装并启动。\n\n可通过桌面快捷方式或任务栏托盘打开。")
}

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
func hidden(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}

func createShortcuts(appPath string) {
	script := fmt.Sprintf(`$w=New-Object -ComObject WScript.Shell;$targets=@([Environment]::GetFolderPath('Desktop'),(Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs'));foreach($d in $targets){$s=$w.CreateShortcut((Join-Path $d 'Hook Reminder.lnk'));$s.TargetPath=%s;$s.WorkingDirectory=%s;$s.IconLocation=%s;$s.Save()}`, psQuote(appPath), psQuote(filepath.Dir(appPath)), psQuote(appPath))
	_ = hidden("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script).Run()
}

func registerToastAppID(appPath string) {
	key := `HKCU\Software\Classes\AppUserModelId\HookSprite`
	_ = hidden("reg.exe", "add", key, "/v", "DisplayName", "/t", "REG_SZ", "/d", "HookSprite", "/f").Run()
	_ = hidden("reg.exe", "add", key, "/v", "IconUri", "/t", "REG_SZ", "/d", "file:///"+strings.ReplaceAll(filepath.ToSlash(appPath), " ", "%20"), "/f").Run()
}

func registerUninstall(appPath, uninstallPath string) {
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\Hook Reminder`
	pairs := [][]string{{"DisplayName", "Hook Reminder"}, {"DisplayVersion", version}, {"Publisher", "Hook Reminder"}, {"DisplayIcon", appPath}, {"UninstallString", uninstallPath}, {"InstallLocation", filepath.Dir(appPath)}}
	for _, p := range pairs {
		_ = hidden("reg.exe", "add", key, "/v", p[0], "/t", "REG_SZ", "/d", p[1], "/f").Run()
	}
	_ = hidden("reg.exe", "add", key, "/v", "NoModify", "/t", "REG_DWORD", "/d", "1", "/f").Run()
	_ = hidden("reg.exe", "add", key, "/v", "NoRepair", "/t", "REG_DWORD", "/d", "1", "/f").Run()
}

func configureFirewall(appPath string) {
	command := fmt.Sprintf(`netsh.exe advfirewall firewall delete rule name="Hook Reminder Webhook" >nul 2>&1 & netsh.exe advfirewall firewall add rule name="Hook Reminder Webhook" dir=in action=allow program="%s" enable=yes profile=private`, strings.ReplaceAll(appPath, `"`, `\"`))
	script := fmt.Sprintf(`Start-Process -FilePath cmd.exe -Verb RunAs -WindowStyle Hidden -Wait -ArgumentList @('/c',%s)`, psQuote(command))
	_ = hidden("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script).Run()
}

func requestQuit() error {
	client := hidden("powershell.exe", "-NoProfile", "-Command", `try { Invoke-WebRequest -Method Post -UseBasicParsing -Uri 'http://127.0.0.1:31807/quit' -TimeoutSec 1 | Out-Null } catch {}`)
	_ = client.Run()
	time.Sleep(800 * time.Millisecond)
	_ = hidden("taskkill.exe", "/IM", "HookReminder.exe", "/F").Run()
	killHelper()
	return nil
}

func killHelper() {
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return
	}
	pidPath := filepath.Join(appdata, "HookReminder", "runtime", "helper.pid")
	data, err := os.ReadFile(pidPath)
	if err != nil {
		return
	}
	pid := strings.TrimSpace(string(data))
	if pid != "" {
		_ = hidden("taskkill.exe", "/PID", pid, "/F").Run()
	}
	_ = os.Remove(pidPath)
}

func message(title, text string) {
	script := fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms;[System.Windows.Forms.MessageBox]::Show(%s,%s,[System.Windows.Forms.MessageBoxButtons]::OK,[System.Windows.Forms.MessageBoxIcon]::Information)|Out-Null`, psQuote(text), psQuote(title))
	_ = hidden("powershell.exe", "-NoProfile", "-Command", script).Run()
}
