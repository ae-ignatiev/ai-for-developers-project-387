package memory_test

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/config"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
)

func bookingStore(t *testing.T) (*memory.Store, domain.Invitation, domain.Invitation) {
	t.Helper()
	now := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)
	storage := memory.New(config.Defaults(), memory.WithClock(&fakeClock{times: []time.Time{now}}))
	invitation := fixedInput()
	invitation.DefaultOfflineLocation = strptr("Офис")
	invitation.Formats = []domain.Format{domain.FormatOffline}
	invitation.OwnerPhone = nil
	first, err := storage.CreateInvitation(invitation)
	if err != nil {
		t.Fatal(err)
	}
	invitation.Formats = []domain.Format{domain.FormatOffline, domain.FormatOnline}
	invitation.OwnerPhone = strptr("+79990000001")
	second, err := storage.CreateInvitation(invitation)
	if err != nil {
		t.Fatal(err)
	}
	return storage, first, second
}

func bookingInput(start time.Time, minutes int) domain.MeetingCreateInput {
	return domain.MeetingCreateInput{
		ExpectedRevision: 1, Start: start, DurationMinutes: minutes,
		Title: "Встреча", WisherName: "Имя", Format: domain.FormatOffline, Location: strptr(" Кафе "),
	}
}

func TestBookingRechecksClockAndWindowAtCreate(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC)
	clock := &fakeClock{times: []time.Time{now, now, now.Add(15 * time.Minute)}}
	cfg := config.Defaults()
	// Keep the default window, but open its last date (a Sunday).
	cfg.WorkingHours["sunday"] = cfg.WorkingHours["monday"]
	storage := memory.New(cfg, memory.WithClock(clock))
	invitation, err := storage.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	availability, err := storage.GetPublicAvailability(invitation.Token, "2026-12-14", 30)
	if err != nil || len(availability.Starts) == 0 || !availability.Starts[0].Equal(now.Add(15*time.Minute)) {
		t.Fatalf("first available start must be after now: %+v, %v", availability, err)
	}
	for _, start := range []time.Time{now, availability.Starts[0], now.AddDate(0, 0, 14)} {
		if _, err := storage.CreateMeeting(invitation.Token, bookingInput(start, 30)); !errors.Is(err, domain.ErrSlotUnavailable) {
			t.Errorf("start %s = %v, want slot unavailable", start, err)
		}
	}
	lastDate, err := storage.GetPublicAvailability(invitation.Token, "2026-12-27", 30)
	if err != nil || len(lastDate.Starts) == 0 {
		t.Fatalf("the fourteenth date must have starts: %+v, %v", lastDate, err)
	}
	afterWindow, err := storage.GetPublicAvailability(invitation.Token, "2026-12-28", 30)
	if err != nil || len(afterWindow.Starts) != 0 {
		t.Fatalf("the fifteenth date must be outside the window: %+v, %v", afterWindow, err)
	}
	beforeBooking := clock.calls
	if _, err := storage.CreateMeeting(invitation.Token, bookingInput(now.Add(30*time.Minute), 30)); err != nil {
		t.Fatal(err)
	}
	if read := clock.calls - beforeBooking; read != 1 {
		t.Errorf("booking read the clock %d times, want one", read)
	}
	meetings, err := storage.ListInvitationMeetings(invitation.ID)
	if err != nil || len(meetings) != 1 || !meetings[0].Start.Equal(now.Add(30*time.Minute)) {
		t.Fatalf("only the next future start can commit: %+v, %v", meetings, err)
	}
}

func TestConcurrentMeetings(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 12, 15, 6, 0, 0, 0, time.UTC)
	online := bookingInput(start.Add(45*time.Minute), 30)
	online.Format = domain.FormatOnline
	online.Location = nil
	online.WisherPhone = strptr("+79990000002")
	tests := []struct {
		name   string
		inputs []domain.MeetingCreateInput
		wins   int
	}{
		{"same start", slices.Repeat([]domain.MeetingCreateInput{bookingInput(start, 30)}, 12), 1},
		{"partial overlap", []domain.MeetingCreateInput{bookingInput(start, 60), bookingInput(start.Add(45*time.Minute), 30)}, 1},
		{"partial overlap across formats", []domain.MeetingCreateInput{bookingInput(start, 60), online}, 1},
		{"touching", []domain.MeetingCreateInput{bookingInput(start, 30), bookingInput(start.Add(30*time.Minute), 60), bookingInput(start.Add(90*time.Minute), 30)}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			storage, first, second := bookingStore(t)
			invitations := []domain.Invitation{first, second}
			begin := make(chan struct{})
			results := make(chan error, len(tt.inputs))
			var done sync.WaitGroup
			for index, input := range tt.inputs {
				invitation := invitations[index%len(invitations)]
				done.Go(func() {
					<-begin
					meeting, err := storage.CreateMeeting(invitation.Token, input)
					if err != nil && meeting != (domain.Meeting{}) {
						t.Errorf("failed create returned a partial Meeting: %+v", meeting)
					}
					results <- err
				})
			}
			close(begin)
			done.Wait()
			close(results)
			wins := 0
			for err := range results {
				switch {
				case err == nil:
					wins++
				case !errors.Is(err, domain.ErrSlotUnavailable):
					t.Errorf("create returned %v, want slot unavailable", err)
				}
			}
			left, err := storage.ListInvitationMeetings(first.ID)
			if err != nil {
				t.Fatal(err)
			}
			right, err := storage.ListInvitationMeetings(second.ID)
			if err != nil {
				t.Fatal(err)
			}
			meetings := append(left, right...)
			if wins != tt.wins || len(meetings) != tt.wins {
				t.Fatalf("successful creates = %d, stored Meetings = %d, want %d", wins, len(meetings), tt.wins)
			}
			for index, a := range meetings {
				for _, b := range meetings[index+1:] {
					if a.Start.Before(b.End) && b.Start.Before(a.End) {
						t.Errorf("stored Meetings overlap: %+v and %+v", a, b)
					}
				}
			}
		})
	}
}

func TestMeetingCreateRacesWithInvitationEditAndRevoke(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 12, 15, 7, 0, 0, 0, time.UTC)
	for range 24 {
		storage, other, invitation := bookingStore(t)
		input := bookingInput(start, 30)
		input.Format = domain.FormatOnline
		input.Location = nil
		input.WisherPhone = strptr("+79990000003")
		begin := make(chan struct{})
		var done sync.WaitGroup
		var meeting domain.Meeting
		var createErr, editErr, revokeErr error
		done.Go(func() {
			<-begin
			meeting, createErr = storage.CreateMeeting(invitation.Token, input)
		})
		done.Go(func() {
			<-begin
			_, editErr = storage.UpdateInvitation(invitation.ID, domain.UpdateInvitationInput{
				ExpectedRevision: 1,
				InvitationParameters: domain.InvitationParameters{
					Name:             "Другой телефон",
					DurationsMinutes: []int{30},
					Formats:          []domain.Format{domain.FormatOnline},
					OwnerPhone:       strptr("+79990000004"),
				},
			})
		})
		done.Go(func() {
			<-begin
			_, revokeErr = storage.RevokeInvitation(invitation.ID)
		})
		close(begin)
		done.Wait()

		if revokeErr != nil {
			t.Fatal(revokeErr)
		}
		wantRevision := 3
		if errors.Is(editErr, domain.ErrInvitationRevoked) {
			wantRevision = 2
		} else if editErr != nil {
			t.Fatalf("racing edit: %v", editErr)
		}
		final, err := storage.GetInvitation(invitation.ID)
		if err != nil || final.Revision != wantRevision || final.Status != domain.StatusRevoked {
			t.Fatalf("final Invitation = %+v, %v; want revoked revision %d", final, err, wantRevision)
		}

		history, err := storage.ListInvitationMeetings(invitation.ID)
		if err != nil {
			t.Fatal(err)
		}
		otherInput := bookingInput(start, 30)
		_, otherErr := storage.CreateMeeting(other.Token, otherInput)
		switch {
		case createErr == nil:
			if !slices.Equal(history, []domain.Meeting{meeting}) || meeting.OwnerPhone != "+79990000001" ||
				meeting.WisherPhone != "+79990000003" || !errors.Is(otherErr, domain.ErrSlotUnavailable) {
				t.Fatalf("commit lost or mutated after revoke: history=%+v, other create=%v", history, otherErr)
			}
		case errors.Is(createErr, domain.ErrInvitationRevoked),
			editErr == nil && errors.Is(createErr, domain.ErrInvitationStale):
			if meeting != (domain.Meeting{}) || len(history) != 0 || otherErr != nil {
				t.Fatalf("failed create changed state: Meeting=%+v, history=%+v, other create=%v", meeting, history, otherErr)
			}
		default:
			t.Fatalf("racing create = %v, edit = %v", createErr, editErr)
		}
	}
}

func TestRevokedInvitationHistoryKeepsPastAndFutureMeetings(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)
	clock := &fakeClock{times: []time.Time{now}}
	storage := memory.New(config.Defaults(), memory.WithClock(clock))
	invitation, err := storage.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	past := now.Add(24 * time.Hour)
	future := past.Add(48 * time.Hour)
	later, err := storage.CreateMeeting(invitation.Token, bookingInput(future, 30))
	if err != nil {
		t.Fatal(err)
	}
	earlier, err := storage.CreateMeeting(invitation.Token, bookingInput(past, 30))
	if err != nil {
		t.Fatal(err)
	}
	clock.times = []time.Time{past.Add(time.Hour)}
	if _, err := storage.RevokeInvitation(invitation.ID); err != nil {
		t.Fatal(err)
	}
	history, err := storage.ListInvitationMeetings(invitation.ID)
	want := []domain.Meeting{earlier, later}
	if err != nil || !slices.Equal(history, want) {
		t.Fatalf("revoked history = %+v, %v; want %+v", history, err, want)
	}
	history[0].Location = "Подмена"
	reread, err := storage.ListInvitationMeetings(invitation.ID)
	if err != nil || !slices.Equal(reread, want) {
		t.Fatalf("changing a returned snapshot mutated history: %+v, %v", reread, err)
	}
	other, err := storage.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	available, err := storage.GetPublicAvailability(other.Token, "2026-12-17", 30)
	if err != nil || len(available.Starts) == 0 || slices.ContainsFunc(available.Starts, future.Equal) {
		t.Fatalf("revoked Meeting's interval should be absent from availability: %+v, %v", available, err)
	}
	if _, err := storage.CreateMeeting(other.Token, bookingInput(future, 30)); !errors.Is(err, domain.ErrSlotUnavailable) {
		t.Fatalf("booking revoked Meeting's interval returned %v", err)
	}
}

func TestOfflineMeetingKeepsFinalLocationAfterInvitationEdit(t *testing.T) {
	t.Parallel()
	storage, first, second := bookingStore(t)
	start := time.Date(2026, 12, 15, 7, 0, 0, 0, time.UTC)
	input := bookingInput(start, 30)
	available, err := storage.GetPublicAvailability(second.Token, "2026-12-15", 30)
	if err != nil || !slices.ContainsFunc(available.Starts, start.Equal) {
		t.Fatalf("original availability: %+v, %v", available, err)
	}
	meeting, err := storage.CreateMeeting(first.Token, input)
	if err != nil || meeting.Location != "Кафе" || !meeting.End.Equal(start.Add(30*time.Minute)) {
		t.Fatalf("created Meeting: %+v, %v", meeting, err)
	}
	_, err = storage.UpdateInvitation(first.ID, domain.UpdateInvitationInput{
		ExpectedRevision: 1,
		InvitationParameters: domain.InvitationParameters{
			Name:                   "Обновление",
			DurationsMinutes:       []int{30},
			Formats:                []domain.Format{domain.FormatOffline},
			DefaultOfflineLocation: strptr("Другое место"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	history, err := storage.ListInvitationMeetings(first.ID)
	if err != nil || len(history) != 1 || history[0] != meeting {
		t.Fatalf("stored snapshot: %+v, %v; want %+v", history, err, meeting)
	}
	available, err = storage.GetPublicAvailability(second.Token, "2026-12-15", 30)
	if err != nil || slices.ContainsFunc(available.Starts, start.Equal) {
		t.Fatalf("availability after booking: %+v, %v", available, err)
	}
	if _, err := storage.CreateMeeting(second.Token, input); !errors.Is(err, domain.ErrSlotUnavailable) {
		t.Fatalf("create from stale availability = %v, want slot unavailable", err)
	}
}

func TestOnlineMeetingKeepsBothPhoneSnapshotsAfterInvitationEdit(t *testing.T) {
	t.Parallel()
	storage, first, _ := bookingStore(t)
	start := time.Date(2026, 12, 15, 7, 0, 0, 0, time.UTC)
	phone := " +79990000003 "
	input := domain.MeetingCreateInput{
		ExpectedRevision: first.Revision, Start: start, DurationMinutes: 30,
		Title: "Встреча", WisherName: "Имя", Format: domain.FormatOnline, WisherPhone: &phone,
	}
	_, err := storage.CreateMeeting(first.Token, input)
	var validation *domain.ValidationError
	want := []domain.FieldError{{Path: "/format", Code: domain.FieldNotAllowed}}
	if !errors.As(err, &validation) || !slices.Equal(validation.Fields, want) {
		t.Fatalf("unoffered online format: %v, want %v", err, want)
	}

	updated, err := storage.UpdateInvitation(first.ID, domain.UpdateInvitationInput{
		ExpectedRevision: 1,
		InvitationParameters: domain.InvitationParameters{
			Name:             "Телефонная встреча",
			DurationsMinutes: []int{30},
			Formats:          []domain.Format{domain.FormatOffline, domain.FormatOnline},
			OwnerPhone:       strptr("+79990000001"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	input.ExpectedRevision = updated.Revision
	meeting, err := storage.CreateMeeting(first.Token, input)
	if err != nil || meeting.Format != domain.FormatOnline || meeting.Location != "" ||
		meeting.OwnerPhone != "+79990000001" || meeting.WisherPhone != "+79990000003" {
		t.Fatalf("created online Meeting: %+v, %v", meeting, err)
	}
	phone = "+79990000004"
	updated, err = storage.UpdateInvitation(first.ID, domain.UpdateInvitationInput{
		ExpectedRevision: updated.Revision,
		InvitationParameters: domain.InvitationParameters{
			Name:             "Новый телефон",
			DurationsMinutes: []int{30},
			Formats:          []domain.Format{domain.FormatOnline},
			OwnerPhone:       strptr("+79990000002"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	input.ExpectedRevision = updated.Revision
	input.Start = start.Add(30 * time.Minute)
	next, err := storage.CreateMeeting(first.Token, input)
	if err != nil || next.OwnerPhone != "+79990000002" || next.WisherPhone != "+79990000004" {
		t.Fatalf("new online Meeting: %+v, %v", next, err)
	}
	history, err := storage.ListInvitationMeetings(first.ID)
	if err != nil || !slices.Equal(history, []domain.Meeting{meeting, next}) {
		t.Fatalf("stored snapshots: %+v, %v", history, err)
	}
}

func TestOfflineMeetingRequiresFinalLocationWithinConfiguredLimit(t *testing.T) {
	t.Parallel()
	cfg := config.Defaults()
	cfg.LocationMaxCodePoints = 2
	now := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)
	storage := memory.New(cfg, memory.WithClock(&fakeClock{times: []time.Time{now}}))
	invitation, err := storage.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	input := bookingInput(time.Date(2026, 12, 15, 7, 0, 0, 0, time.UTC), 30)

	for _, tt := range []struct {
		location string
		code     string
	}{{" \t ", domain.FieldRequired}, {"屋西口", domain.FieldTooLong}} {
		input.Location = &tt.location
		_, err := storage.CreateMeeting(invitation.Token, input)
		var validation *domain.ValidationError
		want := []domain.FieldError{{Path: "/location", Code: tt.code}}
		if !errors.As(err, &validation) || !slices.Equal(validation.Fields, want) {
			t.Errorf("location %q: create error = %#v, want %v", tt.location, err, want)
		}
	}

	input.Location = strptr(" e\u0301 ")
	meeting, err := storage.CreateMeeting(invitation.Token, input)
	if err != nil || meeting.Location != "e\u0301" {
		t.Fatalf("create at limit = %+v, %v", meeting, err)
	}
	history, err := storage.ListInvitationMeetings(invitation.ID)
	if err != nil || len(history) != 1 {
		t.Fatalf("stored Meetings = %+v, %v; want one valid Meeting", history, err)
	}
}
