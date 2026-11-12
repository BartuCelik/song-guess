package config

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"strings"
)

// LoadDotEnv reads KEY=VALUE lines from the first existing file in paths and
// sets them in the process environment. Variables that are already set win,
// so a shell export always overrides the file. Missing files are not an error.
func LoadDotEnv(paths ...string) (string, error) {
	for _, p := range paths {
		f, err := os.Open(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		defer f.Close()

		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
			val = strings.Trim(strings.TrimSpace(val), `"'`)
			if _, set := os.LookupEnv(key); !set {
				os.Setenv(key, val)
			}
		}
		return p, sc.Err()
	}
	return "", nil
}

// DotEnvPaths are tried in order: api/.env, then the repo root .env
// (commands are run from api/).
var DotEnvPaths = []string{".env", "../.env"}
