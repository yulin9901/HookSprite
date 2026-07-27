package core

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type Config struct {
	Version       int                `json:"version"`
	Listener      ListenerConfig     `json:"listener"`
	Notifications NotificationConfig `json:"notifications"`
	App           AppConfig          `json:"app"`
	Character     CharacterConfig    `json:"character"`
	Hooks         []HookConfig       `json:"hooks"`
}

type ListenerConfig struct {
	Enabled bool   `json:"enabled"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
}

type NotificationConfig struct {
	System     bool `json:"system"`
	Sound      bool `json:"sound"`
	Character  bool `json:"character"`
	DurationMS int  `json:"durationMs"`
}

type AppConfig struct {
	AutoStart               bool      `json:"autoStart"`
	MinimizeToTray          bool      `json:"minimizeToTray"`
	WindowWidth             int       `json:"windowWidth"`
	WindowHeight            int       `json:"windowHeight"`
	WindowPosition          *Position `json:"windowPosition,omitempty"`
	WindowMaximized         bool      `json:"windowMaximized"`
	WindowLayoutInitialized bool      `json:"windowLayoutInitialized"`
}

type CharacterConfig struct {
	Enabled      bool              `json:"enabled"`
	PackageName  string            `json:"packageName"`
	Animations   map[string]string `json:"animations"`
	Width        int               `json:"width"`
	Height       int               `json:"height"`
	Opacity      float64           `json:"opacity"`
	AlwaysOnTop  bool              `json:"alwaysOnTop"`
	ClickThrough bool              `json:"clickThrough"`
	Position     *Position         `json:"position,omitempty"`
}

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type HookConfig struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Token   string          `json:"token"`
	Enabled bool            `json:"enabled"`
	Notify  map[string]bool `json:"notify"`
	Note    string          `json:"note"`
}

type Store struct {
	mu     sync.RWMutex
	path   string
	config Config
}

var safeID = regexp.MustCompile(`[^a-z0-9_-]+`)

func RandomToken() string {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf)
}

func NormalizeID(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = safeID.ReplaceAllString(value, "-")
	value = strings.Trim(value, "-")
	if len(value) > 64 {
		value = value[:64]
	}
	if value == "" {
		value = "hook"
	}
	return value
}

func DefaultConfig() Config {
	return Config{
		Version:       1,
		Listener:      ListenerConfig{Enabled: true, Host: "0.0.0.0", Port: 18080},
		Notifications: NotificationConfig{System: true, Sound: true, Character: true, DurationMS: 5000},
		App:           AppConfig{AutoStart: true, MinimizeToTray: true, WindowWidth: 520, WindowHeight: 640},
		Character: CharacterConfig{
			Enabled: true, PackageName: "默认小助手",
			Animations: map[string]string{"idle": "", "success": "", "failed": "", "warning": ""},
			Width:      260, Height: 260, Opacity: 0.96, AlwaysOnTop: true,
		},
		Hooks: []HookConfig{{
			ID: "db-backup", Name: "数据库备份", Token: RandomToken(), Enabled: true,
			Notify: map[string]bool{"success": true, "failed": true, "warning": true, "info": true},
			Note:   "示例 Hook，可编辑或删除",
		}},
	}
}

func clampInt(v, min, max, fallback int) int {
	if v == 0 {
		v = fallback
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func clampFloat(v, min, max, fallback float64) float64 {
	if v == 0 {
		v = fallback
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func NormalizeConfig(c Config) Config {
	d := DefaultConfig()
	c.Version = 1
	if c.Listener.Host != "127.0.0.1" {
		c.Listener.Host = "0.0.0.0"
	}
	c.Listener.Port = clampInt(c.Listener.Port, 1024, 65535, d.Listener.Port)
	c.Notifications.DurationMS = clampInt(c.Notifications.DurationMS, 1000, 30000, d.Notifications.DurationMS)
	c.App.WindowWidth = clampInt(c.App.WindowWidth, 420, 2000, d.App.WindowWidth)
	c.App.WindowHeight = clampInt(c.App.WindowHeight, 480, 1600, d.App.WindowHeight)
	if c.App.WindowPosition != nil && (c.App.WindowPosition.X <= -30000 || c.App.WindowPosition.X >= 100000 || c.App.WindowPosition.Y <= -30000 || c.App.WindowPosition.Y >= 100000) {
		c.App.WindowPosition = nil
	}
	c.Character.Width = clampInt(c.Character.Width, 100, 600, d.Character.Width)
	c.Character.Height = clampInt(c.Character.Height, 100, 600, d.Character.Height)
	c.Character.Opacity = clampFloat(c.Character.Opacity, 0.2, 1, d.Character.Opacity)
	if strings.TrimSpace(c.Character.PackageName) == "" {
		c.Character.PackageName = d.Character.PackageName
	}
	if c.Character.Animations == nil {
		c.Character.Animations = map[string]string{}
	}
	for _, key := range []string{"idle", "success", "failed", "warning"} {
		if _, ok := c.Character.Animations[key]; !ok {
			c.Character.Animations[key] = ""
		}
	}
	if len(c.Hooks) == 0 {
		c.Hooks = d.Hooks
	}
	if len(c.Hooks) > 100 {
		c.Hooks = c.Hooks[:100]
	}
	seen := map[string]bool{}
	for i := range c.Hooks {
		h := &c.Hooks[i]
		base := NormalizeID(h.ID)
		id := base
		for n := 2; seen[id]; n++ {
			id = NormalizeID(base + "-" + itoa(n))
		}
		h.ID = id
		seen[id] = true
		h.Name = strings.TrimSpace(h.Name)
		if h.Name == "" {
			h.Name = "Hook " + itoa(i+1)
		}
		if len(h.Name) > 80 {
			h.Name = h.Name[:80]
		}
		if len(h.Token) < 16 {
			h.Token = RandomToken()
		}
		if h.Notify == nil {
			h.Notify = map[string]bool{}
		}
		for _, key := range []string{"success", "failed", "warning", "info"} {
			if _, ok := h.Notify[key]; !ok {
				h.Notify[key] = true
			}
		}
		if len(h.Note) > 500 {
			h.Note = h.Note[:500]
		}
	}
	return c
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	buf := [20]byte{}
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

func NewStore(path string) *Store { return &Store{path: path} }

func (s *Store) Path() string { return s.path }

func (s *Store) Load() (Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.config = DefaultConfig()
		return s.config, s.saveLocked()
	}
	if err != nil {
		return Config{}, err
	}
	if err := json.Unmarshal(data, &s.config); err != nil {
		_ = os.WriteFile(s.path+".broken", data, 0o600)
		s.config = DefaultConfig()
		return s.config, s.saveLocked()
	}
	s.config = NormalizeConfig(s.config)
	return s.config, s.saveLocked()
}

func (s *Store) Get() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, _ := json.Marshal(s.config)
	var copy Config
	_ = json.Unmarshal(data, &copy)
	return copy
}

func (s *Store) Replace(c Config) (Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config = NormalizeConfig(c)
	return s.config, s.saveLocked()
}

func (s *Store) Update(fn func(*Config) error) (Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	copy := s.config
	data, _ := json.Marshal(s.config)
	_ = json.Unmarshal(data, &copy)
	if err := fn(&copy); err != nil {
		return s.config, err
	}
	s.config = NormalizeConfig(copy)
	return s.config, s.saveLocked()
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.config, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
