package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := l.Addr().(*net.TCPAddr).Port
	l.Close()
	return p
}

func TestNormalizeStatus(t *testing.T) {
	cases := map[string]string{"done": "success", "ERROR": "failed", "warn": "warning", "running": "info"}
	for in, want := range cases {
		if got := NormalizeStatus(in); got != want {
			t.Fatalf("%s -> %s", in, got)
		}
	}
}

func TestHookServer(t *testing.T) {
	port := freePort(t)
	store := NewStore(filepath.Join(t.TempDir(), "config.json"))
	cfg := DefaultConfig()
	cfg.Listener = ListenerConfig{Enabled: true, Host: "127.0.0.1", Port: port}
	cfg.Hooks = []HookConfig{{ID: "backup", Name: "备份", Token: "1234567890abcdef", Enabled: true, Notify: map[string]bool{"success": true, "failed": true, "warning": true, "info": true}}}
	if _, err := store.Replace(cfg); err != nil {
		t.Fatal(err)
	}
	events := make(chan HookEvent, 1)
	server := NewHookServer(store, func(_ HookConfig, e HookEvent) { events <- e })
	server.Start()
	defer server.Stop(context.Background())
	deadline := time.Now().Add(time.Second)
	for !server.State().Running && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !server.State().Running {
		t.Fatalf("server not running: %+v", server.State())
	}
	body, _ := json.Marshal(map[string]any{"status": "done", "title": "完成", "message": "OK", "host": "server-1"})
	resp, err := http.Post(fmt.Sprintf("http://127.0.0.1:%d/hook/backup", port), "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 401 {
		t.Fatalf("unauthorized status=%d", resp.StatusCode)
	}
	resp.Body.Close()
	req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/hook/backup", port), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer 1234567890abcdef")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 202 {
		t.Fatalf("accepted status=%d", resp.StatusCode)
	}
	select {
	case e := <-events:
		if e.Status != "success" || e.Host != "server-1" {
			t.Fatalf("event=%+v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("event not delivered")
	}
}
