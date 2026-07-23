package core

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type HookEvent struct {
	RequestID  string `json:"requestId"`
	HookID     string `json:"hookId"`
	HookName   string `json:"hookName"`
	Status     string `json:"status"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	Host       string `json:"host"`
	Duration   string `json:"duration"`
	ReceivedAt string `json:"receivedAt"`
}

type ListenerState struct {
	Running bool   `json:"running"`
	Error   string `json:"error,omitempty"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
}

type HookServer struct {
	store   *Store
	onEvent func(HookConfig, HookEvent)
	mu      sync.RWMutex
	server  *http.Server
	state   ListenerState
	rateMu  sync.Mutex
	rate    map[string]*rateEntry
}

type rateEntry struct {
	started time.Time
	count   int
}

type hookPayload struct {
	HookID   string `json:"hook_id"`
	Status   string `json:"status"`
	Title    string `json:"title"`
	Message  string `json:"message"`
	Detail   string `json:"detail"`
	Host     string `json:"host"`
	Duration any    `json:"duration"`
}

func NewHookServer(store *Store, onEvent func(HookConfig, HookEvent)) *HookServer {
	return &HookServer{store: store, onEvent: onEvent, rate: map[string]*rateEntry{}}
}

func (s *HookServer) State() ListenerState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *HookServer) setState(st ListenerState) { s.mu.Lock(); s.state = st; s.mu.Unlock() }

func (s *HookServer) Start() {
	_ = s.Stop(context.Background())
	cfg := s.store.Get().Listener
	state := ListenerState{Host: cfg.Host, Port: cfg.Port}
	if !cfg.Enabled {
		s.setState(state)
		return
	}
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		state.Error = err.Error()
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "address already in use") || strings.Contains(msg, "only one usage of each socket address") {
			state.Error = fmt.Sprintf("端口 %d 已被占用", cfg.Port)
		}
		s.setState(state)
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/hook/", s.handleHook)
	mux.HandleFunc("/api/hook", s.handleHook)
	server := &http.Server{Handler: securityHeaders(mux), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	s.mu.Lock()
	s.server = server
	s.state = ListenerState{Running: true, Host: cfg.Host, Port: cfg.Port}
	s.mu.Unlock()
	go func() {
		if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.setState(ListenerState{Error: err.Error(), Host: cfg.Host, Port: cfg.Port})
		}
	}()
}

func (s *HookServer) Stop(ctx context.Context) error {
	s.mu.Lock()
	server := s.server
	s.server = nil
	st := s.state
	st.Running = false
	s.state = st
	s.mu.Unlock()
	if server == nil {
		return nil
	}
	shutdownCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

func (s *HookServer) Restart() { s.Start() }

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *HookServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	count := 0
	for _, h := range s.store.Get().Hooks {
		if h.Enabled {
			count++
		}
	}
	writeJSON(w, 200, map[string]any{"ok": true, "service": "hook-reminder", "hooks": count})
}

func (s *HookServer) allowed(ip string) bool {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	now := time.Now()
	e := s.rate[ip]
	if e == nil || now.Sub(e.started) >= time.Minute {
		s.rate[ip] = &rateEntry{started: now, count: 1}
		return true
	}
	e.count++
	return e.count <= 60
}

func (s *HookServer) handleHook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]any{"ok": false, "error": "仅支持 POST"})
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !s.allowed(ip) {
		writeJSON(w, 429, map[string]any{"ok": false, "error": "请求过于频繁"})
		return
	}
	body := http.MaxBytesReader(w, r.Body, 256*1024)
	defer body.Close()
	var payload hookPayload
	dec := json.NewDecoder(body)
	if err := dec.Decode(&payload); err != nil && !errors.Is(err, io.EOF) {
		status := 400
		if strings.Contains(err.Error(), "request body too large") {
			status = 413
		}
		writeJSON(w, status, map[string]any{"ok": false, "error": "JSON 格式无效或请求体过大"})
		return
	}
	hookID := strings.TrimPrefix(r.URL.Path, "/hook/")
	if r.URL.Path == "/api/hook" {
		hookID = payload.HookID
	}
	var hook *HookConfig
	cfg := s.store.Get()
	for i := range cfg.Hooks {
		h := cfg.Hooks[i]
		if h.ID == hookID {
			hook = &h
			break
		}
	}
	if hook == nil || !hook.Enabled {
		writeJSON(w, 404, map[string]any{"ok": false, "error": "Hook 不存在或已停用"})
		return
	}
	token := strings.TrimSpace(r.Header.Get("X-Hook-Token"))
	if auth := r.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		token = strings.TrimSpace(auth[7:])
	}
	if token == "" {
		token = r.URL.Query().Get("token")
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(hook.Token)) != 1 {
		writeJSON(w, 401, map[string]any{"ok": false, "error": "Token 无效"})
		return
	}
	status := NormalizeStatus(payload.Status)
	message := payload.Message
	if message == "" {
		message = payload.Detail
	}
	if message == "" {
		message = "任务已发送通知"
	}
	title := payload.Title
	if title == "" {
		title = hook.Name + "通知"
	}
	event := HookEvent{
		RequestID: RandomToken()[:24], HookID: hook.ID, HookName: hook.Name, Status: status,
		Title: limitRunes(title, 120), Message: limitRunes(message, 2000), Host: limitRunes(payload.Host, 255),
		Duration: limitRunes(fmt.Sprint(payload.Duration), 100), ReceivedAt: time.Now().Format(time.RFC3339),
	}
	if payload.Duration == nil {
		event.Duration = ""
	}
	if s.onEvent != nil {
		s.onEvent(*hook, event)
	}
	writeJSON(w, 202, map[string]any{"ok": true, "accepted": true, "request_id": event.RequestID})
}

func NormalizeStatus(value string) string {
	s := strings.ToLower(strings.TrimSpace(value))
	switch s {
	case "success", "ok", "completed", "complete", "done":
		return "success"
	case "failed", "failure", "error", "fatal":
		return "failed"
	case "warning", "warn":
		return "warning"
	default:
		return "info"
	}
}

func limitRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}
