//go:build windows

package main

import (
	"context"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"hookreminder/internal/bundle"
	"hookreminder/internal/core"
	"hookreminder/internal/desktop"
	"hookreminder/internal/webui"
)

const version = "1.0.0"
const controlAddress = "127.0.0.1:31807"

func main() {
	if notifyExisting() {
		return
	}
	controlListener, err := net.Listen("tcp", controlAddress)
	if err != nil {
		return
	}
	defer controlListener.Close()

	dataDir := appDataDir()
	paths, err := extractBundle(dataDir)
	if err != nil {
		return
	}
	store := core.NewStore(filepath.Join(dataDir, "config.json"))
	config, err := store.Load()
	if err != nil {
		return
	}
	setAutoStart(config.App.AutoStart)

	quit := make(chan struct{}, 1)
	var uiURL string
	openUI := func() {
		if uiURL != "" {
			openAppWindow(uiURL)
		}
	}

	bridge := desktop.New(desktop.Paths{
		HelperPS1: paths["desktop-helper.ps1"], Icon: paths["assets/icon.ico"],
		State: filepath.Join(dataDir, "runtime", "desktop-state.json"), Command: filepath.Join(dataDir, "runtime", "desktop-command.json"), Position: filepath.Join(dataDir, "runtime", "desktop-position.json"), PID: filepath.Join(dataDir, "runtime", "helper.pid"),
		Assets: map[string]string{"idle": paths["assets/idle.gif"], "success": paths["assets/success.gif"], "failed": paths["assets/failed.gif"], "warning": paths["assets/warning.gif"]},
		Sounds: map[string]string{"success": paths["assets/success.wav"], "failed": paths["assets/failed.wav"], "warning": paths["assets/warning.wav"], "info": paths["assets/success.wav"]},
	})
	if err := bridge.Start(config); err != nil {
		return
	}
	defer bridge.Close()

	hookServer := core.NewHookServer(store, func(h core.HookConfig, event core.HookEvent) {
		if enabled, ok := h.Notify[event.Status]; ok && !enabled {
			return
		}
		bridge.Notify(store.Get(), event)
	})
	hookServer.Start()
	defer hookServer.Stop(context.Background())

	ui := &webui.Server{
		Store: store, HookServer: hookServer, Version: version,
		Assets: webui.Assets{DataDir: dataDir, DefaultAnimations: map[string]string{"idle": paths["assets/idle.gif"], "success": paths["assets/success.gif"], "failed": paths["assets/failed.gif"], "warning": paths["assets/warning.gif"]}},
	}
	ui.Callbacks.OnConfigChanged = func(oldCfg, newCfg core.Config) {
		if oldCfg.Listener != newCfg.Listener {
			hookServer.Restart()
		}
		if oldCfg.App.AutoStart != newCfg.App.AutoStart {
			setAutoStart(newCfg.App.AutoStart)
		}
		bridge.ApplyConfig(newCfg)
	}
	ui.Callbacks.OnTest = func(status string) {
		title := "测试任务完成"
		message := "这是一条 Hook Reminder 测试通知。"
		if status == "failed" {
			title = "测试任务失败"
			message = "用于预览失败提醒效果。"
		}
		if status == "warning" {
			title = "测试警告"
			message = "用于预览警告提醒效果。"
		}
		bridge.Notify(store.Get(), core.HookEvent{Status: status, Title: title, Message: message, Host: "192.168.10.34", Duration: "5分02秒"})
	}
	if err := ui.Start(); err != nil {
		return
	}
	defer ui.Close()
	uiURL = ui.URL()

	controlMux := http.NewServeMux()
	controlMux.HandleFunc("/open", func(w http.ResponseWriter, r *http.Request) { openUI(); w.WriteHeader(204) })
	controlMux.HandleFunc("/quit", func(w http.ResponseWriter, r *http.Request) {
		select {
		case quit <- struct{}{}:
		default:
		}
		w.WriteHeader(204)
	})
	controlServer := &http.Server{Handler: controlMux}
	go controlServer.Serve(controlListener)
	defer controlServer.Close()

	if !hasArg("--background") {
		openUI()
	}

	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	for {
		select {
		case <-ticker.C:
			if command, ok := bridge.ReadCommand(); ok {
				switch command.Command {
				case "open-ui":
					openUI()
				case "toggle-character":
					cfg, _ := store.Update(func(c *core.Config) error { c.Character.Enabled = !c.Character.Enabled; return nil })
					bridge.ApplyConfig(cfg)
				case "quit":
					return
				}
			}
			if pos, ok := bridge.ReadPosition(); ok {
				_, _ = store.Update(func(c *core.Config) error { c.Character.Position = &core.Position{X: pos.X, Y: pos.Y}; return nil })
			}
		case <-quit:
			return
		case <-sig:
			return
		}
	}
}

func appDataDir() string {
	base := os.Getenv("APPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	return filepath.Join(base, "HookReminder")
}

func extractBundle(dataDir string) (map[string]string, error) {
	out := map[string]string{}
	err := fs.WalkDir(bundle.Files, "files", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(name, "files/")
		target := filepath.Join(dataDir, "runtime-files", filepath.FromSlash(rel))
		data, e := bundle.Files.ReadFile(name)
		if e != nil {
			return e
		}
		if e = os.MkdirAll(filepath.Dir(target), 0o755); e != nil {
			return e
		}
		if e = os.WriteFile(target, data, 0o600); e != nil {
			return e
		}
		out[rel] = target
		return nil
	})
	return out, err
}

func hasArg(value string) bool {
	for _, a := range os.Args[1:] {
		if a == value {
			return true
		}
	}
	return false
}

func notifyExisting() bool {
	conn, err := net.DialTimeout("tcp", controlAddress, 250*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	client := http.Client{Timeout: time.Second}
	req, _ := http.NewRequest(http.MethodPost, "http://"+controlAddress+"/open", nil)
	_, _ = client.Do(req)
	return true
}

func edgePath() string {
	candidates := []string{filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"), filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Edge", "Application", "msedge.exe")}
	for _, p := range candidates {
		if p != "" {
			if _, e := os.Stat(p); e == nil {
				return p
			}
		}
	}
	return ""
}

func openAppWindow(url string) {
	var cmd *exec.Cmd
	if edge := edgePath(); edge != "" {
		cmd = exec.Command(edge, "--app="+url, "--no-first-run", "--disable-features=msEdgeSidebarV2")
	} else {
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Start()
}

func setAutoStart(enabled bool) {
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	name := "Hook Reminder"
	var cmd *exec.Cmd
	if enabled {
		value := `"` + os.Args[0] + `" --background`
		cmd = exec.Command("reg.exe", "add", key, "/v", name, "/t", "REG_SZ", "/d", value, "/f")
	} else {
		cmd = exec.Command("reg.exe", "delete", key, "/v", name, "/f")
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Run()
}
