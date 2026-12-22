package memory_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/config"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
)

// The fake clock default is 2026-12-14 07:00 UTC; this instant is Monday
// 2026-12-14 10:00 in Europe/Moscow, so the booking window is 2026-12-14 ..
// 2026-12-27.
func newAvailabilityStore(t *testing.T) (*memory.Store, domain.Invitation) {
	t.Helper()
	clock := &fakeClock{times: []time.Time{time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)}}
	storeUnderTest := memory.New(
		config.Defaults(),
		memory.WithClock(clock),
		memory.WithIDGenerator((&scriptedGenerator{values: []string{"id-1"}}).Next),
		memory.WithTokenGenerator((&scriptedGenerator{values: []string{"token-1"}}).Next),
	)
	created, err := storeUnderTest.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	return storeUnderTest, created
}

func formatStarts(t *testing.T, starts []time.Time) []string {
	t.Helper()
	formatted := make([]string, len(starts))
	for index, start := range starts {
		formatted[index] = start.Format("2006-01-02T15:04:05-07:00")
	}
	return formatted
}

func TestGetPublicAvailabilityReturnsFreeStartsWithRevision(t *testing.T) {
	t.Parallel()
	storeUnderTest, created := newAvailabilityStore(t)

	availability, err := storeUnderTest.GetPublicAvailability(created.Token, "2026-12-15", 60)
	if err != nil {
		t.Fatal(err)
	}
	if availability.Revision != 1 || availability.Date != "2026-12-15" || availability.DurationMinutes != 60 {
		t.Fatalf("availability meta = %+v", availability)
	}
	if availability.Starts == nil {
		t.Fatal("starts = nil, want non-nil")
	}
	got := formatStarts(t, availability.Starts)
	if got[0] != "2026-12-15T09:00:00+03:00" || got[len(got)-1] != "2026-12-15T17:00:00+03:00" {
		t.Fatalf("starts = %v", got)
	}
	for _, start := range availability.Starts {
		if start.Location().String() != "Europe/Moscow" {
			t.Fatalf("start location = %v, want Europe/Moscow", start.Location())
		}
	}
}

func TestGetPublicAvailabilityUsesExactlyOneClockRead(t *testing.T) {
	t.Parallel()
	clock := &fakeClock{times: []time.Time{time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)}}
	storeUnderTest := memory.New(
		config.Defaults(),
		memory.WithClock(clock),
		memory.WithIDGenerator((&scriptedGenerator{values: []string{"id-1"}}).Next),
		memory.WithTokenGenerator((&scriptedGenerator{values: []string{"token-1"}}).Next),
	)
	created, err := storeUnderTest.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	afterCreate := clock.calls
	if _, err := storeUnderTest.GetPublicAvailability(created.Token, "2026-12-15", 60); err != nil {
		t.Fatal(err)
	}
	if clock.calls != afterCreate+1 {
		t.Fatalf("clock calls = %d, want %d", clock.calls, afterCreate+1)
	}
}

func TestGetPublicAvailabilityReflectsEditedDurations(t *testing.T) {
	t.Parallel()
	storeUnderTest, created := newAvailabilityStore(t)
	updated, err := storeUnderTest.UpdateInvitation(created.ID, domain.UpdateInvitationInput{
		ExpectedRevision: created.Revision,
		InvitationParameters: domain.InvitationParameters{
			Name:                   created.Name,
			DurationsMinutes:       []int{600}, // Longer than the default nine-hour workday.
			Formats:                created.Formats,
			DefaultOfflineLocation: created.DefaultOfflineLocation,
			OwnerPhone:             created.OwnerPhone,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	availability, err := storeUnderTest.GetPublicAvailability(created.Token, "2026-12-15", 600)
	if err != nil {
		t.Fatal(err)
	}
	if availability.Revision != updated.Revision || availability.Starts == nil || len(availability.Starts) != 0 {
		t.Fatalf("edited availability = %+v, want the new revision and empty starts", availability)
	}
	_, err = storeUnderTest.GetPublicAvailability(created.Token, "2026-12-15", 60)
	var validationErr *domain.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("availability for removed duration: got %v, want validation error", err)
	}
}

func TestGetPublicAvailabilityRejectsUnknownAndRevokedTokens(t *testing.T) {
	t.Parallel()
	storeUnderTest, created := newAvailabilityStore(t)

	if _, err := storeUnderTest.GetPublicAvailability("missing", "2026-12-15", 60); !errors.Is(err, domain.ErrInvitationNotFound) {
		t.Fatalf("unknown token error = %v", err)
	}
	if _, err := storeUnderTest.GetPublicAvailability("missing", "2026-12-15", 45); !errors.Is(err, domain.ErrInvitationNotFound) {
		t.Fatalf("unknown token with unoffered duration error = %v, want not found", err)
	}
	if _, err := storeUnderTest.RevokeInvitation(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := storeUnderTest.GetPublicAvailability(created.Token, "2026-12-15", 60); !errors.Is(err, domain.ErrInvitationRevoked) {
		t.Fatalf("revoked token error = %v", err)
	}
}

func TestGetPublicAvailabilityValidatesDurationAndDate(t *testing.T) {
	t.Parallel()
	storeUnderTest, created := newAvailabilityStore(t)

	_, err := storeUnderTest.GetPublicAvailability(created.Token, "2026-12-15", 45)
	var validation *domain.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("unoffered duration error = %v, want ValidationError", err)
	}
	if len(validation.Fields) != 1 || validation.Fields[0].Path != "/durationMinutes" {
		t.Fatalf("fields = %+v, want /durationMinutes", validation.Fields)
	}

	if _, err := storeUnderTest.GetPublicAvailability(created.Token, "2026-12-15T00:00:00", 60); !errors.Is(err, domain.ErrInvalidDate) {
		t.Fatalf("malformed date error = %v, want ErrInvalidDate", err)
	}
}

func TestGetPublicAvailabilityEmptyDayIsNonNil(t *testing.T) {
	t.Parallel()
	storeUnderTest, created := newAvailabilityStore(t)

	// Saturday has no working hours in the default schedule.
	weekend, err := storeUnderTest.GetPublicAvailability(created.Token, "2026-12-19", 60)
	if err != nil {
		t.Fatal(err)
	}
	if weekend.Starts == nil || len(weekend.Starts) != 0 {
		t.Fatalf("weekend starts = %#v, want non-nil empty", weekend.Starts)
	}

	// Outside the 14-day booking window.
	outside, err := storeUnderTest.GetPublicAvailability(created.Token, "2026-12-28", 60)
	if err != nil {
		t.Fatal(err)
	}
	if outside.Starts == nil || len(outside.Starts) != 0 {
		t.Fatalf("outside-window starts = %#v, want non-nil empty", outside.Starts)
	}
}

func TestEmptyWorkingWeekDisablesAvailability(t *testing.T) {
	t.Parallel()
	cfg, err := config.Parse(strings.NewReader(`{"workingHours":{}}`))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)
	storage := memory.New(cfg, memory.WithClock(&fakeClock{times: []time.Time{now}}))
	invitation, err := storage.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	availability, err := storage.GetPublicAvailability(invitation.Token, "2026-12-15", 30)
	if err != nil || availability.Starts == nil || len(availability.Starts) != 0 {
		t.Fatalf("empty working week yielded %+v, %v", availability, err)
	}
}

func TestGetPublicAvailabilityHonoursStopSlotsFromConfig(t *testing.T) {
	t.Parallel()
	cfg := config.Defaults()
	cfg.StopSlots = []config.StopSlot{{Date: "2026-12-15", Interval: config.Interval{Start: "12:00", End: "13:00"}}}
	clock := &fakeClock{times: []time.Time{time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)}}
	storeUnderTest := memory.New(
		cfg,
		memory.WithClock(clock),
		memory.WithIDGenerator((&scriptedGenerator{values: []string{"id-1"}}).Next),
		memory.WithTokenGenerator((&scriptedGenerator{values: []string{"token-1"}}).Next),
	)
	created, err := storeUnderTest.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	availability, err := storeUnderTest.GetPublicAvailability(created.Token, "2026-12-15", 60)
	if err != nil {
		t.Fatal(err)
	}
	for _, start := range formatStarts(t, availability.Starts) {
		switch start {
		case "2026-12-15T11:30:00+03:00", "2026-12-15T12:00:00+03:00", "2026-12-15T12:30:00+03:00":
			t.Fatalf("stop-slot leaked into starts: %v", start)
		}
	}
}
