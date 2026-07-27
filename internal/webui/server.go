package webui

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"hookreminder/internal/core"
)

//go:embed static/*
var staticFS embed.FS

type Assets struct {
	DefaultAnimations map[string]string
	DataDir           string
}

type Callbacks struct {
	OnConfigChanged func(oldConfig, newConfig core.Config)
	OnTest          func(status string)
	OnHookTest      func(hook core.HookConfig, status string)
}

type Server struct {
	Store      *core.Store
	HookServer *core.HookServer
	Assets     Assets
	Callbacks  Callbacks
	Version    string
	token      string
	listener   net.Listener
	server     *http.Server
	url        string
}

type stateResponse struct {
	Config         core.Config        `json:"config"`
	ListenerState  core.ListenerState `json:"listenerState"`
	BaseAddresses  []string           `json:"baseAddresses"`
	AppVersion     string             `json:"appVersion"`
	ConfigPath     string             `json:"configPath"`
	CharacterState characterState     `json:"characterState"`
}

type characterState struct {
	Enabled        bool              `json:"enabled"`
	Status         string            `json:"status"`
	ImagePath      string            `json:"imagePath"`
	AnimationPaths map[string]string `json:"animationPaths"`
	EventVersion   int64             `json:"eventVersion"`
}

func randomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) Start() error {
	s.token = randomToken()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	s.listener = ln
	port := ln.Addr().(*net.TCPAddr).Port
	s.url = fmt.Sprintf("http://127.0.0.1:%d/?token=%s", port, s.token)
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRoot)
	mux.HandleFunc("/styles.css", s.handleStatic)
	mux.HandleFunc("/app.js", s.handleStatic)
	mux.HandleFunc("/js/", s.handleStatic)
	mux.HandleFunc("/api/state", s.auth(s.handleState))
	mux.HandleFunc("/api/settings", s.auth(s.handleSettings))
	mux.HandleFunc("/api/hooks", s.auth(s.handleHooks))
	mux.HandleFunc("/api/hooks/", s.auth(s.handleHookItem))
	mux.HandleFunc("/api/test", s.auth(s.handleTest))
	mux.HandleFunc("/api/character/upload", s.auth(s.handleCharacterUpload))
	mux.HandleFunc("/api/character/reset", s.auth(s.handleCharacterReset))
	mux.HandleFunc("/api/character/image", s.auth(s.handleCharacterImage))
	s.server = &http.Server{Handler: securityHeaders(mux), ReadHeaderTimeout: 5 * time.Second}
	go s.server.Serve(ln)
	return nil
}

func (s *Server) URL() string { return s.url }

func (s *Server) Close() error {
	if s.server == nil {
		return nil
	}
	return s.server.Close()
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("hr_session")
		if err != nil || cookie.Value != s.token {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if token := r.URL.Query().Get("token"); token != "" {
		if token != s.token {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "hr_session", Value: s.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	cookie, err := r.Cookie("hr_session")
	if err != nil || cookie.Value != s.token {
		http.Error(w, "请从 Hook Reminder 托盘打开界面", http.StatusUnauthorized)
		return
	}
	data, _ := staticFS.ReadFile("static/index.html")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("hr_session")
	if err != nil || cookie.Value != s.token {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	data, err := fs.ReadFile(staticFS, "static/"+name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(name)))
	_, _ = w.Write(data)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) state() stateResponse {
	cfg := s.Store.Get()
	addresses := []string{}
	if cfg.Listener.Host == "127.0.0.1" {
		addresses = append(addresses, fmt.Sprintf("http://127.0.0.1:%d", cfg.Listener.Port))
	} else {
		type candidate struct {
			url   string
			rank  int
			index int
		}
		candidates := []candidate{}
		seen := map[string]bool{}
		ifaces, _ := net.Interfaces()
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			virtual := strings.Contains(strings.ToLower(iface.Name), "virtual") || strings.Contains(strings.ToLower(iface.Name), "vmware") || strings.Contains(strings.ToLower(iface.Name), "vethernet") || strings.Contains(strings.ToLower(iface.Name), "wsl") || strings.Contains(strings.ToLower(iface.Name), "vbox")
			addrs, _ := iface.Addrs()
			for _, addr := range addrs {
				ip, _, _ := net.ParseCIDR(addr.String())
				ip4 := ip.To4()
				if ip4 == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() || ip4[0] == 169 && ip4[1] == 254 {
					continue
				}
				text := ip4.String()
				if seen[text] {
					continue
				}
				seen[text] = true
				rank := 10
				if ip4[0] == 192 && ip4[1] == 168 {
					rank = 0
				} else if ip4[0] == 10 {
					rank = 1
				} else if ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 {
					rank = 2
				}
				if virtual {
					rank += 20
				}
				candidates = append(candidates, candidate{url: fmt.Sprintf("http://%s:%d", text, cfg.Listener.Port), rank: rank, index: iface.Index})
			}
		}
		sort.SliceStable(candidates, func(i, j int) bool {
			if candidates[i].rank != candidates[j].rank {
				return candidates[i].rank < candidates[j].rank
			}
			return candidates[i].index < candidates[j].index
		})
		for _, c := range candidates {
			addresses = append(addresses, c.url)
		}
	}
	if len(addresses) == 0 {
		addresses = append(addresses, fmt.Sprintf("http://127.0.0.1:%d", cfg.Listener.Port))
	}
	return stateResponse{Config: cfg, ListenerState: s.HookServer.State(), BaseAddresses: addresses, AppVersion: s.Version, ConfigPath: s.Store.Path(), CharacterState: s.characterState()}
}

func (s *Server) characterState() characterState {
	state := characterState{AnimationPaths: map[string]string{}}
	if s.Assets.DataDir == "" {
		return state
	}
	data, err := os.ReadFile(filepath.Join(s.Assets.DataDir, "runtime", "desktop-state.json"))
	if err != nil {
		return state
	}
	var stored struct {
		Enabled        bool              `json:"enabled"`
		Status         string            `json:"status"`
		ImagePath      string            `json:"imagePath"`
		AnimationPaths map[string]string `json:"animationPaths"`
		EventVersion   int64             `json:"eventVersion"`
	}
	if json.Unmarshal(data, &stored) != nil {
		return state
	}
	state.Enabled = stored.Enabled
	state.Status = stored.Status
	state.ImagePath = stored.ImagePath
	state.AnimationPaths = stored.AnimationPaths
	state.EventVersion = stored.EventVersion
	return state
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", 405)
		return
	}
	writeJSON(w, 200, s.state())
}

type boolPtr = *bool

type settingsPatch struct {
	Listener *struct {
		Enabled boolPtr `json:"enabled"`
		Host    *string `json:"host"`
		Port    *int    `json:"port"`
	} `json:"listener"`
	Notifications *struct {
		System     boolPtr `json:"system"`
		Sound      boolPtr `json:"sound"`
		Character  boolPtr `json:"character"`
		DurationMS *int    `json:"durationMs"`
	} `json:"notifications"`
	App *struct {
		AutoStart      boolPtr `json:"autoStart"`
		MinimizeToTray boolPtr `json:"minimizeToTray"`
	} `json:"app"`
	Character *struct {
		Enabled      boolPtr        `json:"enabled"`
		Width        *int           `json:"width"`
		Height       *int           `json:"height"`
		Opacity      *float64       `json:"opacity"`
		AlwaysOnTop  boolPtr        `json:"alwaysOnTop"`
		ClickThrough boolPtr        `json:"clickThrough"`
		Position     *core.Position `json:"position"`
	} `json:"character"`
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}
	var p settingsPatch
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&p); err != nil {
		writeJSON(w, 400, map[string]string{"error": "参数无效"})
		return
	}
	old := s.Store.Get()
	updated, err := s.Store.Update(func(c *core.Config) error {
		if p.Listener != nil {
			if p.Listener.Enabled != nil {
				c.Listener.Enabled = *p.Listener.Enabled
			}
			if p.Listener.Host != nil {
				c.Listener.Host = *p.Listener.Host
			}
			if p.Listener.Port != nil {
				c.Listener.Port = *p.Listener.Port
			}
		}
		if p.Notifications != nil {
			if p.Notifications.System != nil {
				c.Notifications.System = *p.Notifications.System
			}
			if p.Notifications.Sound != nil {
				c.Notifications.Sound = *p.Notifications.Sound
			}
			if p.Notifications.Character != nil {
				c.Notifications.Character = *p.Notifications.Character
			}
			if p.Notifications.DurationMS != nil {
				c.Notifications.DurationMS = *p.Notifications.DurationMS
			}
		}
		if p.App != nil {
			if p.App.AutoStart != nil {
				c.App.AutoStart = *p.App.AutoStart
			}
			if p.App.MinimizeToTray != nil {
				c.App.MinimizeToTray = *p.App.MinimizeToTray
			}
		}
		if p.Character != nil {
			if p.Character.Enabled != nil {
				c.Character.Enabled = *p.Character.Enabled
			}
			if p.Character.Width != nil {
				c.Character.Width = *p.Character.Width
			}
			if p.Character.Height != nil {
				c.Character.Height = *p.Character.Height
			}
			if p.Character.Opacity != nil {
				c.Character.Opacity = *p.Character.Opacity
			}
			if p.Character.AlwaysOnTop != nil {
				c.Character.AlwaysOnTop = *p.Character.AlwaysOnTop
			}
			if p.Character.ClickThrough != nil {
				c.Character.ClickThrough = *p.Character.ClickThrough
			}
			if p.Character.Position != nil {
				position := *p.Character.Position
				c.Character.Position = &position
			}
		}
		return nil
	})
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	if s.Callbacks.OnConfigChanged != nil {
		s.Callbacks.OnConfigChanged(old, updated)
	}
	writeJSON(w, 200, s.state())
}

type hookInput struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Enabled *bool           `json:"enabled"`
	Note    string          `json:"note"`
	Notify  map[string]bool `json:"notify"`
}

func (s *Server) handleHooks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}
	var in hookInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "参数无效"})
		return
	}
	var created core.HookConfig
	_, err := s.Store.Update(func(c *core.Config) error {
		base := core.NormalizeID(in.ID)
		id := base
		for n := 2; ; n++ {
			found := false
			for _, h := range c.Hooks {
				if h.ID == id {
					found = true
					break
				}
			}
			if !found {
				break
			}
			id = base + "-" + strconv.Itoa(n)
		}
		enabled := true
		if in.Enabled != nil {
			enabled = *in.Enabled
		}
		notify := in.Notify
		if notify == nil {
			notify = map[string]bool{"success": true, "failed": true, "warning": true, "info": true}
		}
		created = core.HookConfig{ID: id, Name: in.Name, Token: core.RandomToken(), Enabled: enabled, Notify: notify, Note: in.Note}
		c.Hooks = append(c.Hooks, created)
		return nil
	})
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, created)
}

func (s *Server) handleHookItem(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/hooks/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}
	id := parts[0]
	if len(parts) == 2 && parts[1] == "token" && r.Method == http.MethodPost {
		var token string
		_, err := s.Store.Update(func(c *core.Config) error {
			for i := range c.Hooks {
				if c.Hooks[i].ID == id {
					c.Hooks[i].Token = core.RandomToken()
					token = c.Hooks[i].Token
					return nil
				}
			}
			return errors.New("Hook 不存在")
		})
		if err != nil {
			writeJSON(w, 404, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"token": token})
		return
	}
	if len(parts) == 2 && parts[1] == "test" && r.Method == http.MethodPost {
		var body struct {
			Status string `json:"status"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024)).Decode(&body)
		var hook core.HookConfig
		found := false
		for _, candidate := range s.Store.Get().Hooks {
			if candidate.ID == id {
				hook = candidate
				found = true
				break
			}
		}
		if !found {
			writeJSON(w, 404, map[string]string{"error": "Hook 不存在"})
			return
		}
		if s.Callbacks.OnHookTest != nil {
			s.Callbacks.OnHookTest(hook, core.NormalizeStatus(body.Status))
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
		return
	}
	switch r.Method {
	case http.MethodPut:
		var in hookInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]string{"error": "参数无效"})
			return
		}
		_, err := s.Store.Update(func(c *core.Config) error {
			for i := range c.Hooks {
				if c.Hooks[i].ID == id {
					if strings.TrimSpace(in.Name) != "" {
						c.Hooks[i].Name = in.Name
					}
					if in.Enabled != nil {
						c.Hooks[i].Enabled = *in.Enabled
					}
					c.Hooks[i].Note = in.Note
					if in.Notify != nil {
						c.Hooks[i].Notify = in.Notify
					}
					return nil
				}
			}
			return errors.New("Hook 不存在")
		})
		if err != nil {
			writeJSON(w, 404, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, s.state())
	case http.MethodDelete:
		_, err := s.Store.Update(func(c *core.Config) error {
			if len(c.Hooks) <= 1 {
				return errors.New("至少保留一个 Hook")
			}
			out := c.Hooks[:0]
			found := false
			for _, h := range c.Hooks {
				if h.ID == id {
					found = true
					continue
				}
				out = append(out, h)
			}
			if !found {
				return errors.New("Hook 不存在")
			}
			c.Hooks = out
			return nil
		})
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, s.state())
	default:
		http.Error(w, "Method not allowed", 405)
	}
}

func (s *Server) handleTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if s.Callbacks.OnTest != nil {
		s.Callbacks.OnTest(core.NormalizeStatus(body.Status))
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func allowedExt(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".gif", ".png":
		return true
	}
	return false
}

func (s *Server) handleCharacterUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}
	state := r.URL.Query().Get("state")
	if state != "idle" && state != "success" && state != "failed" && state != "warning" {
		writeJSON(w, 400, map[string]string{"error": "状态无效"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 20*1024*1024)
	if err := r.ParseMultipartForm(20 * 1024 * 1024); err != nil {
		writeJSON(w, 400, map[string]string{"error": "上传文件无效"})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "缺少文件"})
		return
	}
	defer file.Close()
	if !allowedExt(header.Filename) {
		writeJSON(w, 400, map[string]string{"error": "仅支持 GIF、PNG"})
		return
	}
	dir := filepath.Join(s.Assets.DataDir, "characters", "custom")
	_ = os.MkdirAll(dir, 0o755)
	target := filepath.Join(dir, state+strings.ToLower(filepath.Ext(header.Filename)))
	out, err := os.Create(target)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	_, copyErr := io.Copy(out, file)
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		writeJSON(w, 500, map[string]string{"error": "保存失败"})
		return
	}
	old := s.Store.Get()
	updated, _ := s.Store.Update(func(c *core.Config) error {
		c.Character.PackageName = "自定义角色"
		c.Character.Animations[state] = target
		return nil
	})
	if s.Callbacks.OnConfigChanged != nil {
		s.Callbacks.OnConfigChanged(old, updated)
	}
	writeJSON(w, 200, s.state())
}

func (s *Server) handleCharacterReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}
	old := s.Store.Get()
	updated, _ := s.Store.Update(func(c *core.Config) error {
		c.Character.PackageName = "默认小助手"
		c.Character.Animations = map[string]string{"idle": "", "success": "", "failed": "", "warning": ""}
		return nil
	})
	if s.Callbacks.OnConfigChanged != nil {
		s.Callbacks.OnConfigChanged(old, updated)
	}
	writeJSON(w, 200, s.state())
}

func (s *Server) animationPath(state string) string {
	cfg := s.Store.Get()
	if p := cfg.Character.Animations[state]; p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return s.Assets.DefaultAnimations[state]
}

func (s *Server) handleCharacterImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", 405)
		return
	}
	state := r.URL.Query().Get("state")
	if state == "" {
		state = "idle"
	}
	path := s.animationPath(state)
	file, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(path)))
	_, _ = io.Copy(w, file)
}
