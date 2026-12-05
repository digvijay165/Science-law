package main

import (
	"bufio"
	"log/slog"
	"os"
	"strings"
)

// loadDotEnv reads KEY=VALUE lines from a local .env file (development convenience).
// Real environment variables always win, so production can inject secrets without a file.
func loadDotEnv(path string, log *slog.Logger) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, exists := os.LookupEnv(k); !exists {
			_ = os.Setenv(k, v)
			n++
		}
	}
	log.Info("loaded .env", "keys", n)
}
