package webui

import (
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
