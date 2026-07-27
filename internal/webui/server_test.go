package webui

import (
	"bytes"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path/filepath"
	"testing"

	"hookreminder/internal/core"
)

func TestServerAuthenticationAndState(t *testing.T) {
	store := core.NewStore(filepath.Join(t.TempDir(), "config.json"))
	if _, err := store.Load(); err != nil {
		t.Fatal(err)
	}
	hooks := core.NewHookServer(store, nil)
	srv := &Server{Store: store, HookServer: hooks, Version: "test"}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar}
	resp, err := client.Get(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("root status=%d", resp.StatusCode)
	}

	base, _ := url.Parse(srv.URL())
	resp, err = client.Get(base.Scheme + "://" + base.Host + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("state status=%d", resp.StatusCode)
	}

	unauth := &http.Client{}
	resp, err = unauth.Get(base.Scheme + "://" + base.Host + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthorized status=%d", resp.StatusCode)
	}
}

func TestServerHookTestAndModuleRoute(t *testing.T) {
	store := core.NewStore(filepath.Join(t.TempDir(), "config.json"))
	if _, err := store.Load(); err != nil {
		t.Fatal(err)
	}
	hooks := core.NewHookServer(store, nil)
	var tested core.HookEvent
	srv := &Server{
		Store: store, HookServer: hooks, Version: "test",
		Callbacks: Callbacks{OnHookTest: func(hook core.HookConfig, status string) {
			tested = core.HookEvent{HookID: hook.ID, Status: status}
		}},
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar}
	resp, err := client.Get(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	base, _ := url.Parse(srv.URL())
	module, err := client.Get(base.Scheme + "://" + base.Host + "/js/views.js")
	if err != nil {
		t.Fatal(err)
	}
	module.Body.Close()
	if module.StatusCode != http.StatusOK {
		t.Fatalf("module status=%d", module.StatusCode)
	}

	hookID := store.Get().Hooks[0].ID
	req, err := http.NewRequest(http.MethodPost, base.Scheme+"://"+base.Host+"/api/hooks/"+hookID+"/test", bytes.NewBufferString(`{"status":"warning"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	testResp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	testResp.Body.Close()
	if testResp.StatusCode != http.StatusOK {
		t.Fatalf("hook test status=%d", testResp.StatusCode)
	}
	if tested.HookID != hookID || tested.Status != "warning" {
		t.Fatalf("unexpected callback: %+v", tested)
	}
}
