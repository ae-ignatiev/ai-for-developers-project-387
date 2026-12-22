package memory_test

import (
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/config"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
)

func TestOwnerScheduleReadsClockOncePerSnapshot(t *testing.T) {
	t.Parallel()
	clock := &fakeClock{times: []time.Time{
		time.Date(2026, 12, 31, 20, 59, 0, 0, time.UTC),
		time.Date(2026, 12, 31, 21, 0, 0, 0, time.UTC),
	}}
	storage := memory.New(config.Defaults(), memory.WithClock(clock))

	dashboard, err := storage.GetDashboard()
	if err != nil || dashboard.CurrentDate != "2026-12-31" || dashboard.Meetings == nil || len(dashboard.Meetings) != 0 || clock.calls != 1 {
		t.Fatalf("dashboard = %+v, error %v, clock calls %d", dashboard, err, clock.calls)
	}
	calendar, err := storage.GetCalendar("")
	if err != nil || calendar.CurrentDate != "2027-01-01" || calendar.Month != "2027-01" || calendar.Meetings == nil || len(calendar.Meetings) != 0 || clock.calls != 2 {
		t.Fatalf("calendar = %+v, error %v, clock calls %d", calendar, err, clock.calls)
	}
}
