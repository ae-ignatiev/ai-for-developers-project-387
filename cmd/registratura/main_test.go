package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInvalidConfigStopsProcessBeforeListen(t *testing.T) {
	if os.Getenv("REGISTRATURA_TEST_STARTUP") == "1" {
		main()
		return
	}
	dir := t.TempDir()
	for _, scenario := range []struct {
		name, path, body string
	}{
		{"empty path", "", ""},
		{"missing file", filepath.Join(dir, "missing.json"), ""},
		{"unreadable directory", dir, ""},
		{"malformed JSON", filepath.Join(dir, "malformed.json"), `{"workingHours":`},
		{"trailing JSON", filepath.Join(dir, "trailing.json"), `{} {}`},
		{"unknown field", filepath.Join(dir, "unknown.json"), `{"unknown":1}`},
		{"duplicate field", filepath.Join(dir, "duplicate.json"), `{"bookingWindowDays":2,"bookingWindowDays":3}`},
		{"null", filepath.Join(dir, "null.json"), `{"workingHours":null}`},
		{"wrong type", filepath.Join(dir, "type.json"), `{"bookingWindowDays":"2"}`},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			if scenario.body != "" {
				if err := os.WriteFile(scenario.path, []byte(scenario.body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			process := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestInvalidConfigStopsProcessBeforeListen$")
			process.Env = append(os.Environ(), "REGISTRATURA_TEST_STARTUP=1",
				"REGISTRATURA_CONFIG="+scenario.path, "PORT=0")
			output, err := process.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || strings.Contains(string(output), "listening on") {
				t.Fatalf("invalid config must exit before listening: %v\n%s", err, output)
			}
		})
	}
}
