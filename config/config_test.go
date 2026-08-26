package config

import (
	"os"
	"testing"
)

func TestDefaults(t *testing.T) {
	os.Unsetenv("HTTP_ADDR")
	os.Unsetenv("DB_PATH")
	c := Load()
	if c.Addr == "" || c.DBPath == "" || c.SessionTTL == "" {
		t.Fatal("defaults")
	}
}
func TestEnvironmentOverrides(t *testing.T) {
	os.Setenv("HTTP_ADDR", ":9000")
	os.Setenv("DB_PATH", "/tmp/a.db")
	defer os.Unsetenv("HTTP_ADDR")
	defer os.Unsetenv("DB_PATH")
	c := Load()
	if c.Addr != ":9000" || c.DBPath != "/tmp/a.db" {
		t.Fatal("override")
	}
}
