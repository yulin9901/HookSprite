//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	if !confirm("卸载 Hook Reminder", "确定卸载 Hook Reminder 吗？") {
		return
	}
	deleteData := confirm("删除配置", "是否同时删除 Hook 配置和自定义角色？")
	requestQuit()
	installDir := filepath.Dir(os.Args[0])
	removeShortcuts()
	unregister()
	removeFirewall()
	if deleteData {
		appdata := os.Getenv("APPDATA")
		if appdata != "" {
			_ = os.RemoveAll(filepath.Join(appdata, "HookReminder"))
		}
	}
	message("卸载完成", "Hook Reminder 已卸载。")
	command := fmt.Sprintf(`timeout /t 2 /nobreak >nul & rmdir /s /q "%s"`, installDir)
	cmd := exec.Command("cmd.exe", "/C", command)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Start()
}
func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
func hidden(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}
func confirm(title, text string) bool {
	script := fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms;$r=[System.Windows.Forms.MessageBox]::Show(%s,%s,[System.Windows.Forms.MessageBoxButtons]::YesNo,[System.Windows.Forms.MessageBoxIcon]::Question);if($r -eq [System.Windows.Forms.DialogResult]::Yes){exit 0}else{exit 1}`, psQuote(text), psQuote(title))
	return hidden("powershell.exe", "-NoProfile", "-Command", script).Run() == nil
}
func message(title, text string) {
	script := fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms;[System.Windows.Forms.MessageBox]::Show(%s,%s)|Out-Null`, psQuote(text), psQuote(title))
	_ = hidden("powershell.exe", "-NoProfile", "-Command", script).Run()
}
func requestQuit() {
	_ = hidden("powershell.exe", "-NoProfile", "-Command", `try { Invoke-WebRequest -Method Post -UseBasicParsing -Uri 'http://127.0.0.1:31807/quit' -TimeoutSec 1 | Out-Null } catch {}`).Run()
	time.Sleep(time.Second)
	_ = hidden("taskkill.exe", "/IM", "HookReminder.exe", "/F").Run()
	killHelper()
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
func removeShortcuts() {
	script := `Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path ([Environment]::GetFolderPath('Desktop')) 'Hook Reminder.lnk');Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\Hook Reminder.lnk')`
	_ = hidden("powershell.exe", "-NoProfile", "-Command", script).Run()
}
func unregister() {
	_ = hidden("reg.exe", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\Hook Reminder`, "/f").Run()
	_ = hidden("reg.exe", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "Hook Reminder", "/f").Run()
	_ = hidden("reg.exe", "delete", `HKCU\Software\Classes\AppUserModelId\HookSprite`, "/f").Run()
}
func removeFirewall() {
	script := `Start-Process -FilePath netsh.exe -Verb RunAs -WindowStyle Hidden -Wait -ArgumentList @('advfirewall','firewall','delete','rule','name=Hook Reminder Webhook')`
	_ = hidden("powershell.exe", "-NoProfile", "-Command", script).Run()
}
