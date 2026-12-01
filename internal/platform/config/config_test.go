package config

import (
	"testing"
	"time"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(nil, envMap(nil))
	if err != nil {
		t.Fatalf("Load defaults failed: %v", err)
	}
	if cfg.BindAddr != "127.0.0.1:3333" {
		t.Errorf("BindAddr = %q, want 127.0.0.1:3333", cfg.BindAddr)
	}
	if len(cfg.AllowedHosts) != 2 || cfg.AllowedHosts[0] != "localhost:3333" || cfg.AllowedHosts[1] != "127.0.0.1:3333" {
		t.Errorf("AllowedHosts = %v, want [localhost:3333 127.0.0.1:3333]", cfg.AllowedHosts)
	}
	if cfg.CompileTimeout != 15*time.Second {
		t.Errorf("CompileTimeout = %v, want 15s", cfg.CompileTimeout)
	}
}

func TestNonLoopbackBindAddrRequiresAccessToken(t *testing.T) {
	_, err := Load(nil, envMap(map[string]string{
		"BIND_ADDR": "0.0.0.0:3333",
	}))
	if err == nil {
		t.Fatalf("expected startup error when BIND_ADDR=0.0.0.0:3333 and ACCESS_TOKEN is empty")
	}

	cfg, err := Load(nil, envMap(map[string]string{
		"BIND_ADDR":    "0.0.0.0:3333",
		"ACCESS_TOKEN": "secret-token-123",
	}))
	if err != nil {
		t.Fatalf("expected success with ACCESS_TOKEN set: %v", err)
	}
	if cfg.BindAddr != "0.0.0.0:3333" || cfg.AccessToken != "secret-token-123" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestNonLoopbackAllowedHostRequiresAccessToken(t *testing.T) {
	_, err := Load(nil, envMap(map[string]string{
		"BIND_ADDR":     "127.0.0.1:3333",
		"ALLOWED_HOSTS": "localhost:3333,needcode.internal:3333",
	}))
	if err == nil {
		t.Fatalf("expected startup error when ALLOWED_HOSTS contains non-loopback host without ACCESS_TOKEN")
	}

	cfg, err := Load(nil, envMap(map[string]string{
		"BIND_ADDR":     "127.0.0.1:3333",
		"ALLOWED_HOSTS": "localhost:3333,needcode.internal:3333",
		"ACCESS_TOKEN":  "secret-token-123",
	}))
	if err != nil {
		t.Fatalf("expected success with ACCESS_TOKEN set: %v", err)
	}
	if len(cfg.AllowedHosts) != 2 || cfg.AllowedHosts[1] != "needcode.internal:3333" {
		t.Fatalf("unexpected AllowedHosts: %v", cfg.AllowedHosts)
	}
}

func TestDerivesPortForAllowedHosts(t *testing.T) {
	cfg, err := Load(nil, envMap(map[string]string{
		"BIND_ADDR": "127.0.0.1:4567",
	}))
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(cfg.AllowedHosts) != 2 || cfg.AllowedHosts[0] != "localhost:4567" || cfg.AllowedHosts[1] != "127.0.0.1:4567" {
		t.Fatalf("AllowedHosts = %v", cfg.AllowedHosts)
	}
}
