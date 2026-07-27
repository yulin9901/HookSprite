package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeID(t *testing.T) {
	if got := NormalizeID(" Database Backup 01 "); got != "database-backup-01" {
		t.Fatalf("unexpected id: %s", got)
	}
	if got := NormalizeID("../../bad id"); got != "bad-id" {
		t.Fatalf("unexpected safe id: %s", got)
	}
}

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(filepath.Join(dir, "config.json"))
	cfg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Hooks) != 1 {
		t.Fatalf("hooks=%d", len(cfg.Hooks))
	}
	_, err = store.Update(func(c *Config) error { c.Listener.Port = 19001; c.Hooks[0].Name = "测试 Hook"; return nil })
	if err != nil {
		t.Fatal(err)
	}
	store2 := NewStore(filepath.Join(dir, "config.json"))
	cfg2, err := store2.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg2.Listener.Port != 19001 || cfg2.Hooks[0].Name != "测试 Hook" {
		t.Fatalf("roundtrip failed: %+v", cfg2)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json")); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeLimits(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Listener.Port = 999999
	cfg.Listener.Host = "8.8.8.8"
	cfg.Character.Width = 20
	cfg.Character.Height = 900
	cfg.Character.Opacity = 4
	cfg = NormalizeConfig(cfg)
	if cfg.Listener.Port != 65535 || cfg.Listener.Host != "0.0.0.0" {
		t.Fatalf("listener %+v", cfg.Listener)
	}
	if cfg.Character.Width != 100 || cfg.Character.Height != 600 || cfg.Character.Opacity != 1 {
		t.Fatalf("character %+v", cfg.Character)
	}
}

func TestWindowDefaultsAndNormalization(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.App.WindowWidth != 520 || cfg.App.WindowHeight != 640 || cfg.App.WindowPosition != nil || cfg.App.WindowMaximized || cfg.App.WindowLayoutInitialized {
		t.Fatalf("unexpected window defaults: %+v", cfg.App)
	}
	cfg.App.WindowWidth = 300
	cfg.App.WindowHeight = 300
	cfg.App.WindowPosition = &Position{X: 200000, Y: -200000}
	cfg = NormalizeConfig(cfg)
	if cfg.App.WindowWidth != 420 || cfg.App.WindowHeight != 480 || cfg.App.WindowPosition != nil {
		t.Fatalf("unexpected normalized window config: %+v", cfg.App)
	}
}
