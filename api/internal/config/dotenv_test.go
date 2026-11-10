package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "# comment\nSG_A=from-file\nexport SG_B=\"quoted\"\nSG_C=from-file\nnot-a-pair\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SG_C", "from-shell")

	got, err := LoadDotEnv(filepath.Join(dir, "missing.env"), path)
	if err != nil {
		t.Fatal(err)
	}
	if got != path {
		t.Errorf("loaded %q, want %q", got, path)
	}
	t.Cleanup(func() { os.Unsetenv("SG_A"); os.Unsetenv("SG_B") })

	for key, want := range map[string]string{"SG_A": "from-file", "SG_B": "quoted", "SG_C": "from-shell"} {
		if v := os.Getenv(key); v != want {
			t.Errorf("%s = %q, want %q", key, v, want)
		}
	}
}

func TestLoadDotEnvNoFile(t *testing.T) {
	got, err := LoadDotEnv(filepath.Join(t.TempDir(), "nope"))
	if err != nil || got != "" {
		t.Errorf("got (%q, %v), want (\"\", nil)", got, err)
	}
}
