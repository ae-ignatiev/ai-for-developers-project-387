package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadSource(t *testing.T) {
	t.Setenv("REGISTRATURA_CONFIG", "")
	if _, err := Load(); err == nil {
		t.Fatal("explicit empty path must fail")
	}
	t.Setenv("REGISTRATURA_CONFIG", filepath.Join(t.TempDir(), "missing.json"))
	if _, err := Load(); err == nil {
		t.Fatal("missing explicit file must fail")
	}
	path := filepath.Join(t.TempDir(), "schedule.json")
	if err := os.WriteFile(path, []byte(`{"bookingWindowDays":2}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REGISTRATURA_CONFIG", path)
	c, err := Load()
	if err != nil || c.BookingWindowDays != 2 {
		t.Fatalf("explicit file: %+v %v", c, err)
	}
	t.Setenv("REGISTRATURA_CONFIG", filepath.Join(t.TempDir(), "unreadable"))
	if err := os.Mkdir(os.Getenv("REGISTRATURA_CONFIG"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Fatal("unreadable directory must fail")
	}
	if err := os.Unsetenv("REGISTRATURA_CONFIG"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"bookingWindowDays":3}`), 0600); err != nil {
		t.Fatal(err)
	}
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(previous) })
	c, err = Load()
	if err != nil || c.BookingWindowDays != 14 {
		t.Fatalf("unset config should use defaults without reading config.json: %+v %v", c, err)
	}
}

func TestDefaultsAndOverrides(t *testing.T) {
	tests := []struct {
		name  string
		json  string
		check func(t *testing.T, c Config)
	}{
		{"defaults", `{}`, func(t *testing.T, c Config) {
			t.Helper()
			if c.OwnerTimeZone != "Europe/Moscow" || c.BookingWindowDays != 14 || c.UpcomingMeetingsLimit != 30 || c.StartGridMinutes != 15 || c.LocationMaxCodePoints != 250 || len(c.WorkingHours["monday"]) != 1 || len(c.WorkingHours["sunday"]) != 0 || len(c.StopSlots) != 0 {
				t.Fatalf("unexpected defaults: %+v", c)
			}
		}},
		{"scalars and stops", `{"ownerTimeZone":"America/New_York","bookingWindowDays":7,"upcomingMeetingsLimit":12,"startGridMinutes":30,"locationMaxCodePoints":42,"stopSlots":[{"date":"2026-12-18","start":"09:00","end":"10:00"}]}`, func(t *testing.T, c Config) {
			t.Helper()
			if c.OwnerTimeZone != "America/New_York" || c.BookingWindowDays != 7 || c.UpcomingMeetingsLimit != 12 || c.StartGridMinutes != 30 || c.LocationMaxCodePoints != 42 || len(c.StopSlots) != 1 || len(c.WorkingHours["friday"]) != 1 {
				t.Fatalf("unexpected overrides: %+v", c)
			}
		}},
		{"week replacement", `{"workingHours":{"monday":[{"start":"09:00","end":"12:00"}]}}`, func(t *testing.T, c Config) {
			t.Helper()
			if len(c.WorkingHours) != 1 || len(c.WorkingHours["monday"]) != 1 {
				t.Fatalf("week not replaced: %+v", c.WorkingHours)
			}
		}},
		{"empty week", `{"workingHours":{}}`, func(t *testing.T, c Config) {
			t.Helper()
			if len(c.WorkingHours) != 0 {
				t.Fatalf("week not empty: %+v", c.WorkingHours)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Parse(strings.NewReader(tt.json))
			if err != nil {
				t.Fatal(err)
			}
			tt.check(t, c)
		})
	}
}

func TestInvalidConfig(t *testing.T) {
	tests := []string{
		`null`, `[]`,
		`{"WorkingHours":{}}`, `{"workingHours":{"monday":[{"Start":"09:00","end":"10:00"}]}}`,
		`{"stopSlots":[{"date":"2026-12-18","start":"09:00","start":"09:15","end":"10:00"}]}`,
		`{"bookingWindowDays":null}`, `{"workingHours":{"monday":null}}`,
		`{"stopSlots":[null]}`, `{"ownerTimeZone":4}`, `{"bookingWindowDays":1.5}`,
		`{"bookingWindowDays":0}`, `{"upcomingMeetingsLimit":0}`, `{"upcomingMeetingsLimit":-1}`, `{"upcomingMeetingsLimit":1.5}`, `{"locationMaxCodePoints":0}`, `{"startGridMinutes":7}`,
		`{"ownerTimeZone":"Local"}`, `{"ownerTimeZone":"No/Such_Zone"}`,
		`{"mystery":1}`, `{"workingHours":{"MONDAY":[]}}`,
		`{"bookingWindowDays":3,"bookingWindowDays":4}`,
		`{"workingHours":{"monday":[],"monday":[]}}`,
		`{"stopSlots":[{"date":"2026-02-29","start":"09:00","end":"10:00"}]}`,
		`{"stopSlots":[{"date":"2026-12-18","start":"09:01","end":"10:00"}]}`,
		`{"stopSlots":[{"date":"2026-12-18","start":"10:00","end":"09:00"}]}`,
		`{"workingHours":{"monday":[{"start":"09:00","end":"10:00"},{"start":"09:30","end":"11:00"}]}}`,
		`{"workingHours":{"monday":[{"start":"+9:00","end":"10:00"}]}}`,
		`{"workingHours":{"monday":[{"start":"24:00","end":"24:00"}]}}`,
		`{"workingHours":{"monday":[{"start":"09:00","end":"25:00"}]}}`,
		`{"stopSlots":[{"date":"2026-12-18","start":"09:00","end":"10:00","extra":1}]}`,
		`{"stopSlots":[{"date":"2026-12-18","start":"09:00","end":"10:00","start":"09:00"}]}`,
		`{"stopSlots":{}}`, `{"workingHours":[]}`,
		`{"bookingWindowDays":1} true`, `{"bookingWindowDays":`, `{`,
	}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := Parse(strings.NewReader(input)); err == nil {
				t.Fatal("expected invalid config to fail")
			}
		})
	}
}

func TestTouchingWorkAndOverlappingStops(t *testing.T) {
	c, err := Parse(strings.NewReader(`{"workingHours":{"monday":[{"start":"10:00","end":"11:00"},{"start":"09:00","end":"10:00"}]},"stopSlots":[{"date":"2026-12-18","start":"00:00","end":"24:00"},{"date":"2026-12-18","start":"09:00","end":"10:00"}]}`))
	if err != nil || len(c.WorkingHours["monday"]) != 2 || len(c.StopSlots) != 2 {
		t.Fatalf("touching and overlapping intervals must be valid: %+v, %v", c, err)
	}
}
