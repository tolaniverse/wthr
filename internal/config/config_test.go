package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.toml")

	c, err := Load(path)
	if err != nil || c != (Config{}) {
		t.Fatalf("Load(missing) = %+v, %v; want zero, nil", c, err)
	}

	for k, v := range map[string]string{"city": "Lagos, Nigeria", "unit": "Fahrenheit", "experimental": "true"} {
		if err := c.Set(k, v); err != nil {
			t.Fatalf("Set(%s): %v", k, err)
		}
	}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Config{City: "Lagos, Nigeria", Unit: "f", Experimental: true}
	if got != want {
		t.Errorf("round trip = %+v, want %+v", got, want)
	}
}

func TestSetRejectsBadValues(t *testing.T) {
	var c Config
	for k, v := range map[string]string{"unit": "x", "experimental": "maybe", "colour": "red"} {
		if err := c.Set(k, v); err == nil {
			t.Errorf("Set(%s, %s) should fail", k, v)
		}
	}
}

func TestLoadRejectsBadUnit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(`unit = "r"`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Error("Load should reject an invalid unit")
	}
}

func TestPath(t *testing.T) {
	env := map[string]string{"WTHR_CONFIG": "/x/wthr.toml", "XDG_CONFIG_HOME": "/xdg"}
	getenv := func(k string) string { return env[k] }
	if p, _ := Path(getenv); p != "/x/wthr.toml" {
		t.Errorf("WTHR_CONFIG not honored: %s", p)
	}
	delete(env, "WTHR_CONFIG")
	if p, _ := Path(getenv); p != filepath.Join("/xdg", "wthr", "config.toml") {
		t.Errorf("XDG_CONFIG_HOME not honored: %s", p)
	}
}
