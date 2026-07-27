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
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"hookreminder/internal/bundle"
	"hookreminder/internal/core"
	"hookreminder/internal/desktop"
	"hookreminder/internal/webui"
)

const version = "1.0.0"
const controlAddress = "127.0.0.1:31807"

var (
	user32              = syscall.NewLazyDLL("user32.dll")
	findWindow          = user32.NewProc("FindWindowW")
	showWindow          = user32.NewProc("ShowWindow")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
	getWindowRect       = user32.NewProc("GetWindowRect")
	setWindowPos        = user32.NewProc("SetWindowPos")
	isWindowVisible     = user32.NewProc("IsWindowVisible")
	isWindowIconic      = user32.NewProc("IsIconic")
	monitorFromRect     = user32.NewProc("MonitorFromRect")
	monitorFromPoint    = user32.NewProc("MonitorFromPoint")
	getMonitorInfo      = user32.NewProc("GetMonitorInfoW")
	getCursorPos        = user32.NewProc("GetCursorPos")
	getSystemMetrics    = user32.NewProc("GetSystemMetrics")
	enumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
	isWindowZoomed      = user32.NewProc("IsZoomed")
	setDPIContext       = user32.NewProc("SetProcessDpiAwarenessContext")
	setDPIAware         = user32.NewProc("SetProcessDPIAware")
	uiWindowMu          sync.Mutex
	uiLaunchUntil       time.Time
)

const (
	uiWindowTitle        = "HookSprite"
	defaultWindowWidth   = 520
	defaultWindowHeight  = 640
	minWindowWidth       = 420
	minWindowHeight      = 480
	monitorDefaultToNull = 0
	dpiPerMonitorAwareV2 = ^uintptr(3)
	swpNoMove            = 0x0002
	swpNoZOrder          = 0x0004
	swpNoActivate        = 0x0010
	monitorInfofPrimary  = 0x00000001
	swMaximize           = 3
)

type nativePoint struct{ X, Y int32 }

type nativeRect struct{ Left, Top, Right, Bottom int32 }

type nativeMonitorInfo struct {
	Size       uint32
	Monitor    nativeRect
	Work       nativeRect
	Flags      uint32
	DeviceName [32]uint16
}

type uiWindowTracker struct {
	lastRect     nativeRect
	known        bool
	visible      bool
	pendingSince time.Time
	lastSaved    time.Time
}

func main() {
	setWindowsDPIAwareness()
	if notifyExisting(!hasArg("--background")) {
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
	var uiWindowTracker uiWindowTracker
	openUI := func() {
		if uiURL != "" {
			openAppWindow(uiURL, store)
		}
	}

	bridge := desktop.New(desktop.Paths{
		HelperPS1: paths["desktop-helper.ps1"], Icon: paths["assets/icon.ico"],
		State: filepath.Join(dataDir, "runtime", "desktop-state.json"), Command: filepath.Join(dataDir, "runtime", "desktop-command.json"), Position: filepath.Join(dataDir, "runtime", "desktop-position.json"), PID: filepath.Join(dataDir, "runtime", "helper.pid"),
		Assets: map[string]string{"idle": paths["assets/catgirl-idle.gif"], "success": paths["assets/catgirl-success.gif"], "failed": paths["assets/catgirl-failed.gif"], "warning": paths["assets/catgirl-warning.gif"]},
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
		Assets: webui.Assets{DataDir: dataDir, DefaultAnimations: map[string]string{"idle": paths["assets/catgirl-idle.gif"], "success": paths["assets/catgirl-success.gif"], "failed": paths["assets/catgirl-failed.gif"], "warning": paths["assets/catgirl-warning.gif"]}},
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
	ui.Callbacks.OnHookTest = func(hook core.HookConfig, status string) {
		title := hook.Name + "测试通知"
		message := "这是当前 Hook 的测试通知。"
		if status == "failed" {
			title += "失败"
			message = "用于验证失败提醒配置。"
		} else if status == "warning" {
			title += "告警"
			message = "用于验证告警提醒配置。"
		} else if status == "success" {
			title += "成功"
			message = "用于验证成功提醒配置。"
		}
		bridge.Notify(store.Get(), core.HookEvent{HookID: hook.ID, HookName: hook.Name, Status: status, Title: title, Message: message})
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
			uiWindowTracker.Observe(store)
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

func notifyExisting(openWindow bool) bool {
	conn, err := net.DialTimeout("tcp", controlAddress, 250*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	if !openWindow {
		return true
	}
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

func (t *uiWindowTracker) Observe(store *core.Store) {
	rect, visible := currentUIWindowRect()
	now := time.Now()
	if !visible {
		if t.visible && t.known {
			t.save(store, t.lastRect, now)
		}
		t.visible = false
		return
	}
	t.visible = true
	if !t.known || !sameNativeRect(t.lastRect, rect) {
		t.lastRect = rect
		t.known = true
		t.pendingSince = now
	}
	if t.pendingSince.IsZero() || now.Sub(t.pendingSince) < 700*time.Millisecond {
		return
	}
	t.save(store, rect, now)
}

func (t *uiWindowTracker) save(store *core.Store, rect nativeRect, now time.Time) {
	if !t.lastSaved.IsZero() && now.Sub(t.lastSaved) < 700*time.Millisecond {
		return
	}
	width := int(rect.Right - rect.Left)
	height := int(rect.Bottom - rect.Top)
	if width < minWindowWidth || height < minWindowHeight {
		return
	}
	position := &core.Position{X: int(rect.Left), Y: int(rect.Top)}
	maximized := false
	if handle := findUIWindow(); handle != 0 {
		if zoomed, _, _ := isWindowZoomed.Call(handle); zoomed != 0 {
			maximized = true
		}
	}
	_, _ = store.Update(func(c *core.Config) error {
		c.App.WindowWidth = width
		c.App.WindowHeight = height
		c.App.WindowPosition = position
		c.App.WindowMaximized = maximized
		c.App.WindowLayoutInitialized = true
		return nil
	})
	t.lastSaved = now
}

func sameNativeRect(a, b nativeRect) bool {
	return a.Left == b.Left && a.Top == b.Top && a.Right == b.Right && a.Bottom == b.Bottom
}

func currentUIWindowRect() (nativeRect, bool) {
	handle := findUIWindow()
	if handle == 0 {
		return nativeRect{}, false
	}
	if visible, _, _ := isWindowVisible.Call(handle); visible == 0 {
		return nativeRect{}, false
	}
	if iconic, _, _ := isWindowIconic.Call(handle); iconic != 0 {
		return nativeRect{}, false
	}
	var rect nativeRect
	if result, _, _ := getWindowRect.Call(handle, uintptr(unsafe.Pointer(&rect))); result == 0 {
		return nativeRect{}, false
	}
	width := rect.Right - rect.Left
	height := rect.Bottom - rect.Top
	if width < minWindowWidth || height < minWindowHeight {
		newWidth := width
		newHeight := height
		if newWidth < minWindowWidth {
			newWidth = minWindowWidth
		}
		if newHeight < minWindowHeight {
			newHeight = minWindowHeight
		}
		setWindowPos.Call(handle, 0, 0, 0, uintptr(newWidth), uintptr(newHeight), swpNoMove|swpNoZOrder|swpNoActivate)
		rect.Right = rect.Left + newWidth
		rect.Bottom = rect.Top + newHeight
	}
	return rect, true
}

func findUIWindow() uintptr {
	for _, name := range []string{uiWindowTitle, "Hook 提醒器"} {
		title, err := syscall.UTF16PtrFromString(name)
		if err != nil {
			continue
		}
		handle, _, _ := findWindow.Call(0, uintptr(unsafe.Pointer(title)))
		if handle != 0 {
			return handle
		}
	}
	return 0
}

func openAppWindow(url string, store *core.Store) {
	uiWindowMu.Lock()
	defer uiWindowMu.Unlock()

	if focusUIWindow() {
		uiLaunchUntil = time.Time{}
		return
	}
	if time.Now().Before(uiLaunchUntil) {
		return
	}
	uiLaunchUntil = time.Now().Add(2 * time.Second)

	maximized, err := launchAppWindow(url, store)
	if err != nil {
		uiLaunchUntil = time.Time{}
		return
	}
	go retryOpeningUI(url, store, maximized)
}

func launchAppWindow(url string, store *core.Store) (bool, error) {
	var cmd *exec.Cmd
	maximized := false
	if edge := edgePath(); edge != "" {
		var windowRect nativeRect
		_, windowRect, maximized = prepareUIWindowConfig(store)
		width := int(windowRect.Right - windowRect.Left)
		height := int(windowRect.Bottom - windowRect.Top)
		args := []string{"--app=" + url, "--new-window", "--window-size=" + strconv.Itoa(width) + "," + strconv.Itoa(height), "--window-position=" + strconv.Itoa(int(windowRect.Left)) + "," + strconv.Itoa(int(windowRect.Top)), "--no-first-run", "--disable-features=msEdgeSidebarV2"}
		if maximized {
			args = append(args, "--start-maximized")
		}
		cmd = exec.Command(edge, args...)
	} else {
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return false, err
	}
	return maximized, nil
}

func retryOpeningUI(url string, store *core.Store, maximize bool) {
	time.Sleep(1200 * time.Millisecond)
	for attempt := 0; attempt < 8; attempt++ {
		uiWindowMu.Lock()
		if _, visible := currentUIWindowRect(); visible {
			if maximize {
				maximizeUIWindow()
			}
			uiWindowMu.Unlock()
			return
		}
		if attempt == 0 {
			uiLaunchUntil = time.Now().Add(2 * time.Second)
			_, _ = launchAppWindow(url, store)
		}
		uiWindowMu.Unlock()
		time.Sleep(350 * time.Millisecond)
	}
}

func maximizeUIWindow() bool {
	handle := findUIWindow()
	if handle == 0 {
		return false
	}
	showWindow.Call(handle, swMaximize)
	return true
}

func focusUIWindow() bool {
	handle := findUIWindow()
	if handle == 0 {
		return false
	}
	if visible, _, _ := isWindowVisible.Call(handle); visible == 0 {
		return false
	}
	if iconic, _, _ := isWindowIconic.Call(handle); iconic == 0 {
		var rect nativeRect
		if result, _, _ := getWindowRect.Call(handle, uintptr(unsafe.Pointer(&rect))); result == 0 || rect.Left <= -30000 || rect.Top <= -30000 || rect.Right <= rect.Left || rect.Bottom <= rect.Top {
			return false
		}
	}
	showWindow.Call(handle, 9)
	setForegroundWindow.Call(handle)
	_, restored := currentUIWindowRect()
	return restored
}

func prepareUIWindowConfig(store *core.Store) (core.Config, nativeRect, bool) {
	config := store.Get()
	if !config.App.WindowLayoutInitialized {
		config, _ = store.Update(func(c *core.Config) error {
			c.App.WindowWidth = defaultWindowWidth
			c.App.WindowHeight = defaultWindowHeight
			c.App.WindowPosition = nil
			c.App.WindowMaximized = true
			c.App.WindowLayoutInitialized = true
			return nil
		})
		return config, primaryWorkArea(), true
	}
	width := config.App.WindowWidth
	height := config.App.WindowHeight
	if width < minWindowWidth {
		width = defaultWindowWidth
	}
	if height < minWindowHeight {
		height = defaultWindowHeight
	}
	if config.App.WindowPosition != nil {
		saved := nativeRect{Left: int32(config.App.WindowPosition.X), Top: int32(config.App.WindowPosition.Y), Right: int32(config.App.WindowPosition.X + width), Bottom: int32(config.App.WindowPosition.Y + height)}
		if monitor, _, _ := monitorFromRect.Call(uintptr(unsafe.Pointer(&saved)), monitorDefaultToNull); monitor != 0 {
			return config, saved, config.App.WindowMaximized
		}
		config, _ = store.Update(func(c *core.Config) error {
			c.App.WindowWidth = defaultWindowWidth
			c.App.WindowHeight = defaultWindowHeight
			c.App.WindowPosition = nil
			c.App.WindowMaximized = false
			c.App.WindowLayoutInitialized = true
			return nil
		})
		width = defaultWindowWidth
		height = defaultWindowHeight
	}
	work := primaryWorkArea()
	if width > int(work.Right-work.Left) {
		width = int(work.Right - work.Left)
	}
	if height > int(work.Bottom-work.Top) {
		height = int(work.Bottom - work.Top)
	}
	left := work.Left + int32((int(work.Right-work.Left)-width)/2)
	top := work.Top + int32((int(work.Bottom-work.Top)-height)/2)
	return config, nativeRect{Left: left, Top: top, Right: left + int32(width), Bottom: top + int32(height)}, false
}

func primaryWorkArea() nativeRect {
	var primary nativeRect
	found := false
	callback := syscall.NewCallback(func(_ uintptr, monitor uintptr, _ uintptr, _ uintptr) uintptr {
		var info nativeMonitorInfo
		info.Size = uint32(unsafe.Sizeof(info))
		if result, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); result != 0 && info.Flags&monitorInfofPrimary != 0 {
			primary = info.Work
			found = true
			return 0
		}
		return 1
	})
	if result, _, _ := enumDisplayMonitors.Call(0, 0, callback, 0); result != 0 && found {
		return primary
	}
	return currentWorkArea()
}

func currentWorkArea() nativeRect {
	point := nativePoint{}
	if result, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&point))); result == 0 {
		point = nativePoint{}
	}
	monitor, _, _ := monitorFromPoint.Call(packPoint(point), monitorDefaultToNull)
	if monitor != 0 {
		var info nativeMonitorInfo
		info.Size = uint32(unsafe.Sizeof(info))
		if result, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); result != 0 {
			return info.Work
		}
	}
	width, _, _ := getSystemMetrics.Call(0)
	height, _, _ := getSystemMetrics.Call(1)
	return nativeRect{Right: int32(width), Bottom: int32(height)}
}

func packPoint(point nativePoint) uintptr {
	return uintptr(uint64(uint32(point.X)) | uint64(uint32(point.Y))<<32)
}

func setWindowsDPIAwareness() {
	if result, _, _ := setDPIContext.Call(dpiPerMonitorAwareV2); result == 0 {
		_, _, _ = setDPIAware.Call()
	}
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
