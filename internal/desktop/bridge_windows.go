//go:build windows

package desktop

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	"hookreminder/internal/core"
)

type Paths struct {
	HelperPS1 string
	Icon      string
	State     string
	Command   string
	Position  string
	PID       string
	Assets    map[string]string
	Sounds    map[string]string
}

type State struct {
	Enabled            bool              `json:"enabled"`
	Width              int               `json:"width"`
	Height             int               `json:"height"`
	Opacity            float64           `json:"opacity"`
	AlwaysOnTop        bool              `json:"alwaysOnTop"`
	ClickThrough       bool              `json:"clickThrough"`
	X                  *int              `json:"x,omitempty"`
	Y                  *int              `json:"y,omitempty"`
	ImagePath          string            `json:"imagePath"`
	AnimationPaths     map[string]string `json:"animationPaths"`
	Status             string            `json:"status"`
	Title              string            `json:"title"`
	Message            string            `json:"message"`
	SystemNotification bool              `json:"systemNotification"`
	Sound              bool              `json:"sound"`
	SoundPath          string            `json:"soundPath"`
	EventVersion       int64             `json:"eventVersion"`
}

type Bridge struct {
	mu       sync.Mutex
	paths    Paths
	state    State
	cmd      *exec.Cmd
	resetSeq int64
}

type Command struct {
	Command   string `json:"command"`
	Timestamp int64  `json:"timestamp"`
}

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func New(paths Paths) *Bridge { return &Bridge{paths: paths} }

func (b *Bridge) Start(config core.Config) error {
	b.stopPreviousHelper()
	_ = os.Remove(b.paths.Command)
	_ = os.Remove(b.paths.Position)
	b.ApplyConfig(config)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden", "-File", b.paths.HelperPS1,
		"-StatePath", b.paths.State, "-CommandPath", b.paths.Command, "-PositionPath", b.paths.Position, "-IconPath", b.paths.Icon)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := cmd.Start(); err != nil {
		return err
	}
	b.mu.Lock()
	b.cmd = cmd
	b.mu.Unlock()
	if b.paths.PID != "" {
		_ = os.MkdirAll(filepath.Dir(b.paths.PID), 0o755)
		_ = os.WriteFile(b.paths.PID, []byte(strconv.Itoa(cmd.Process.Pid)), 0o600)
	}
	go func() {
		_ = cmd.Wait()
		if b.paths.PID != "" {
			_ = os.Remove(b.paths.PID)
		}
	}()
	return nil
}

func (b *Bridge) stopPreviousHelper() {
	data, err := os.ReadFile(b.paths.PID)
	if err != nil {
		return
	}

	pid, err := strconv.Atoi(string(data))
	if err != nil || pid <= 0 || pid == os.Getpid() {
		_ = os.Remove(b.paths.PID)
		return
	}

	pidText := strconv.Itoa(pid)
	script := `$p=Get-CimInstance Win32_Process -Filter "ProcessId=` + pidText + `";if($p -and $p.CommandLine -like '*desktop-helper.ps1*'){Stop-Process -Id ` + pidText + ` -Force}`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	_ = cmd.Run()
	_ = os.Remove(b.paths.PID)
}

func (b *Bridge) animation(config core.Config, status string) string {
	if p := config.Character.Animations[status]; p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if p := b.paths.Assets[status]; p != "" {
		return p
	}
	return b.paths.Assets["idle"]
}

func (b *Bridge) animationPaths(config core.Config) map[string]string {
	paths := map[string]string{}
	for _, status := range []string{"idle", "success", "failed", "warning"} {
		paths[status] = b.animation(config, status)
	}
	return paths
}

func (b *Bridge) ApplyConfig(config core.Config) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.state.Enabled = config.Character.Enabled && config.Notifications.Character
	b.state.Width = config.Character.Width
	b.state.Height = config.Character.Height
	b.state.Opacity = config.Character.Opacity
	b.state.AlwaysOnTop = config.Character.AlwaysOnTop
	b.state.ClickThrough = config.Character.ClickThrough
	b.state.AnimationPaths = b.animationPaths(config)
	if config.Character.Position != nil {
		x, y := config.Character.Position.X, config.Character.Position.Y
		b.state.X = &x
		b.state.Y = &y
	} else {
		b.state.X = nil
		b.state.Y = nil
	}
	if b.state.Status == "" || b.state.Status == "idle" {
		b.state.Status = "idle"
		b.state.ImagePath = b.animation(config, "idle")
	}
	b.writeLocked()
}

func (b *Bridge) Notify(config core.Config, event core.HookEvent) {
	b.mu.Lock()
	b.resetSeq++
	seq := b.resetSeq
	b.state.Enabled = config.Character.Enabled && config.Notifications.Character
	b.state.Width = config.Character.Width
	b.state.Height = config.Character.Height
	b.state.Opacity = config.Character.Opacity
	b.state.AlwaysOnTop = config.Character.AlwaysOnTop
	b.state.ClickThrough = config.Character.ClickThrough
	b.state.AnimationPaths = b.animationPaths(config)
	if config.Character.Position != nil {
		x, y := config.Character.Position.X, config.Character.Position.Y
		b.state.X = &x
		b.state.Y = &y
	}
	b.state.Status = event.Status
	b.state.ImagePath = b.animation(config, event.Status)
	b.state.Title = event.Title
	msg := event.Message
	if event.Host != "" {
		msg += "\n主机：" + event.Host
	}
	if event.Duration != "" {
		msg += "\n耗时：" + event.Duration
	}
	b.state.Message = msg
	b.state.SystemNotification = config.Notifications.System
	b.state.Sound = config.Notifications.Sound
	b.state.SoundPath = b.paths.Sounds[event.Status]
	b.state.EventVersion = time.Now().UnixNano()
	b.writeLocked()
	b.mu.Unlock()
	time.AfterFunc(time.Duration(config.Notifications.DurationMS)*time.Millisecond, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.resetSeq != seq {
			return
		}
		b.state.Status = "idle"
		b.state.ImagePath = b.animation(config, "idle")
		b.state.Title = ""
		b.state.Message = ""
		b.writeLocked()
	})
}

func (b *Bridge) writeLocked() {
	data, _ := json.Marshal(b.state)
	tmp := b.paths.State + ".tmp"
	_ = os.MkdirAll(filepath.Dir(b.paths.State), 0o755)
	if os.WriteFile(tmp, data, 0o600) == nil {
		_ = os.Rename(tmp, b.paths.State)
	}
}

func stripBOM(data []byte) []byte { return bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}) }

func (b *Bridge) ReadCommand() (Command, bool) {
	data, err := os.ReadFile(b.paths.Command)
	if err != nil {
		return Command{}, false
	}
	_ = os.Remove(b.paths.Command)
	var c Command
	if json.Unmarshal(stripBOM(data), &c) != nil {
		return Command{}, false
	}
	return c, true
}

func (b *Bridge) ReadPosition() (Position, bool) {
	data, err := os.ReadFile(b.paths.Position)
	if err != nil {
		return Position{}, false
	}
	_ = os.Remove(b.paths.Position)
	var p Position
	if json.Unmarshal(stripBOM(data), &p) != nil {
		return Position{}, false
	}
	return p, true
}

func (b *Bridge) Close() {
	b.mu.Lock()
	cmd := b.cmd
	b.cmd = nil
	b.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	if b.paths.PID != "" {
		_ = os.Remove(b.paths.PID)
	}
}

func (b *Bridge) PID() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cmd == nil || b.cmd.Process == nil {
		return ""
	}
	return strconv.Itoa(b.cmd.Process.Pid)
}
