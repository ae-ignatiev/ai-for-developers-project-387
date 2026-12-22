package memory_test

import (
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/config"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/store"
)

type fakeClock struct {
	times []time.Time
	calls int
}

func (c *fakeClock) Now() time.Time {
	c.calls++
	if len(c.times) == 0 {
		return time.Date(2026, 12, 19, 7, 0, 0, 0, time.UTC)
	}
	if len(c.times) == 1 {
		return c.times[0]
	}
	value := c.times[0]
	c.times = c.times[1:]
	return value
}

type scriptedGenerator struct {
	values []string
	err    error
	calls  int
}

func (g *scriptedGenerator) Next() (string, error) {
	g.calls++
	if g.err != nil {
		return "", g.err
	}
	if len(g.values) == 0 {
		return "", errors.New("script exhausted")
	}
	value := g.values[0]
	if len(g.values) > 1 {
		g.values = g.values[1:]
	}
	return value, nil
}

func fixedInput() domain.CreateInvitationInput {
	return domain.CreateInvitationInput{
		Name:             "  Подбор времени  ",
		DurationsMinutes: []int{60, 30},
		Formats:          []domain.Format{domain.FormatOffline, domain.FormatOnline},
		OwnerPhone:       strptr("+79991234567"),
	}
}

func strptr(value string) *string { return &value }

func newTestStore(now time.Time, ids, tokens *scriptedGenerator) *memory.Store {
	return memory.New(
		config.Defaults(),
		memory.WithClock(&fakeClock{times: []time.Time{now}}),
		memory.WithIDGenerator(ids.Next),
		memory.WithTokenGenerator(tokens.Next),
	)
}

func TestNewStoreStartsWithoutPreviousInvitationsTokensOrMeetings(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)
	first := newTestStore(now, &scriptedGenerator{values: []string{"invitation", "meeting"}}, &scriptedGenerator{values: []string{"old-token"}})
	empty, err := first.ListInvitations()
	if err != nil {
		t.Fatal(err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("initial list = %#v, want non-nil empty", empty)
	}
	created, err := first.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 12, 15, 7, 0, 0, 0, time.UTC)
	input := bookingInput(start, 30)
	meeting, err := first.CreateMeeting(created.Token, input)
	if err != nil {
		t.Fatal(err)
	}
	if history, err := first.ListInvitationMeetings(created.ID); err != nil || len(history) != 1 || history[0] != meeting {
		t.Fatalf("original Invitation history = %+v, %v; want the booked Meeting", history, err)
	}

	second := newTestStore(now, &scriptedGenerator{values: []string{"invitation", "meeting"}}, &scriptedGenerator{values: []string{"new-token"}})
	if list, err := second.ListInvitations(); err != nil || list == nil || len(list) != 0 {
		t.Fatalf("new store list = %+v, %v; want non-nil empty", list, err)
	}
	if _, err := second.GetInvitation(created.ID); !errors.Is(err, domain.ErrInvitationNotFound) {
		t.Fatalf("old Invitation lookup = %v; want not found", err)
	}
	if _, err := second.GetPublicInvitation(created.Token); !errors.Is(err, domain.ErrInvitationNotFound) {
		t.Fatalf("old token lookup = %v; want not found", err)
	}

	// Reuse the Invitation ID so retained Meeting history cannot hide behind
	// the failed lookup of the old Invitation.
	replacement, err := second.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	if history, err := second.ListInvitationMeetings(replacement.ID); err != nil || history == nil || len(history) != 0 {
		t.Fatalf("new Invitation history = %+v, %v; want non-nil empty", history, err)
	}
	if _, err := second.CreateMeeting(replacement.Token, input); err != nil {
		t.Fatalf("booking the previous start in the new Store: %v", err)
	}
}

func TestCreateInvitationIdentityAndTimestamps(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 19, 10, 30, 0, 0, time.FixedZone("MSK", 3*60*60))
	clock := &fakeClock{times: []time.Time{now}}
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
	if created.ID != "id-1" || created.Token != "token-1" {
		t.Fatalf("identity = %q %q", created.ID, created.Token)
	}
	if created.Status != domain.StatusActive || created.Revision != 1 {
		t.Fatalf("status/revision = %s %d", created.Status, created.Revision)
	}
	wantTime := now.UTC()
	if !created.CreatedAt.Equal(wantTime) || !created.UpdatedAt.Equal(wantTime) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("timestamps = %v %v, want %v UTC", created.CreatedAt, created.UpdatedAt, wantTime)
	}
	if created.RevokedAt != nil {
		t.Fatalf("revokedAt = %v, want nil", created.RevokedAt)
	}
	if created.PublicPath() != "/i/token-1" {
		t.Fatalf("publicPath = %q", created.PublicPath())
	}
	if created.Name != "Подбор времени" {
		t.Fatalf("name not trimmed: %q", created.Name)
	}
	if len(created.DurationsMinutes) != 2 || created.DurationsMinutes[0] != 30 || created.DurationsMinutes[1] != 60 {
		t.Fatalf("durations = %v", created.DurationsMinutes)
	}
	if clock.calls != 1 {
		t.Fatalf("clock calls = %d, want 1", clock.calls)
	}
}

func TestStoreRejectsInvalidInputWithoutGeneratingOrWriting(t *testing.T) {
	t.Parallel()
	ids := &scriptedGenerator{err: errors.New("must not be called")}
	tokens := &scriptedGenerator{err: errors.New("must not be called")}
	storeUnderTest := newTestStore(time.Now(), ids, tokens)
	_, err := storeUnderTest.CreateInvitation(domain.CreateInvitationInput{})
	var validation *domain.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("error = %v, want ValidationError", err)
	}
	if ids.calls != 0 || tokens.calls != 0 {
		t.Fatalf("generators called on invalid input: %d %d", ids.calls, tokens.calls)
	}
	if list, err := storeUnderTest.ListInvitations(); err != nil || len(list) != 0 {
		t.Fatalf("invalid input wrote an invitation: %v %v", list, err)
	}
}

func TestStoreDetachesValuesAtEveryBoundary(t *testing.T) {
	t.Parallel()
	location := "Офис"
	phone := "+79991234567"
	input := domain.CreateInvitationInput{
		Name:                   "Встреча",
		Description:            strptr("Описание"),
		DurationsMinutes:       []int{60, 30},
		Formats:                []domain.Format{domain.FormatOnline, domain.FormatOffline},
		DefaultOfflineLocation: &location,
		OwnerPhone:             &phone,
	}
	storeUnderTest := newTestStore(time.Now(), &scriptedGenerator{values: []string{"id-1"}}, &scriptedGenerator{values: []string{"token-1"}})
	created, err := storeUnderTest.CreateInvitation(input)
	if err != nil {
		t.Fatal(err)
	}
	input.DurationsMinutes[0] = 999
	input.Formats[0] = "changed"
	*input.Description = "changed"
	location = "changed"
	phone = "changed"

	created.DurationsMinutes[0] = 15
	created.Formats[0] = "changed"
	*created.Description = "changed"
	*created.DefaultOfflineLocation = "changed"
	*created.OwnerPhone = "changed"
	created.Name = "changed"

	stored, err := storeUnderTest.GetInvitation("id-1")
	if err != nil {
		t.Fatal(err)
	}
	if stored.DurationsMinutes[0] != 30 || stored.Formats[0] != domain.FormatOffline || stored.Name != "Встреча" {
		t.Fatalf("store mutated through returned value: %+v", stored)
	}
	if *stored.Description != "Описание" || *stored.DefaultOfflineLocation != "Офис" || *stored.OwnerPhone != "+79991234567" {
		t.Fatalf("store pointers mutated through returned value: %+v", stored)
	}

	list, err := storeUnderTest.ListInvitations()
	if err != nil {
		t.Fatal(err)
	}
	list[0].DurationsMinutes[0] = 999
	list[0].Name = "changed"
	listAgain, err := storeUnderTest.ListInvitations()
	if err != nil {
		t.Fatal(err)
	}
	if listAgain[0].DurationsMinutes[0] != 30 || listAgain[0].Name != "Встреча" {
		t.Fatalf("store mutated through list: %+v", listAgain)
	}

	public, err := storeUnderTest.GetPublicInvitation("token-1")
	if err != nil {
		t.Fatal(err)
	}
	public.DurationsMinutes[0] = 999
	public.Formats[0] = "changed"
	*public.Description = "changed"
	publicAgain, err := storeUnderTest.GetPublicInvitation("token-1")
	if err != nil {
		t.Fatal(err)
	}
	if publicAgain.DurationsMinutes[0] != 30 || publicAgain.Formats[0] != domain.FormatOffline || *publicAgain.Description != "Описание" {
		t.Fatalf("store mutated through public value: %+v", publicAgain)
	}
}

func TestListInvitationsOrdersNewestThenID(t *testing.T) {
	t.Parallel()
	clock := &fakeClock{times: []time.Time{
		time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 19, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 19, 11, 0, 0, 0, time.UTC),
	}}
	ids := &scriptedGenerator{values: []string{"b", "a", "c"}}
	tokens := &scriptedGenerator{values: []string{"t1", "t2", "t3"}}
	storeUnderTest := memory.New(
		config.Defaults(),
		memory.WithClock(clock),
		memory.WithIDGenerator(ids.Next),
		memory.WithTokenGenerator(tokens.Next),
	)
	for range 3 {
		if _, err := storeUnderTest.CreateInvitation(fixedInput()); err != nil {
			t.Fatal(err)
		}
	}
	list, err := storeUnderTest.ListInvitations()
	if err != nil {
		t.Fatal(err)
	}
	got := []string{list[0].ID, list[1].ID, list[2].ID}
	want := []string{"a", "c", "b"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

func TestDefaultIDAndTokenEncoding(t *testing.T) {
	t.Parallel()
	storeUnderTest := memory.New(config.Defaults())
	idPattern := regexp.MustCompile(`^[A-Za-z0-9_-]{22}$`)
	tokenPattern := regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	seenIDs := map[string]bool{}
	seenTokens := map[string]bool{}
	for range 10 {
		created, err := storeUnderTest.CreateInvitation(fixedInput())
		if err != nil {
			t.Fatal(err)
		}
		if !idPattern.MatchString(created.ID) {
			t.Fatalf("id = %q, want 22 URL-safe raw base64 chars", created.ID)
		}
		if !tokenPattern.MatchString(created.Token) {
			t.Fatalf("token = %q, want 43 URL-safe raw base64 chars", created.Token)
		}
		idBytes, err := base64.RawURLEncoding.DecodeString(created.ID)
		if err != nil || len(idBytes) != 16 {
			t.Fatalf("id decodes to %d bytes, err %v", len(idBytes), err)
		}
		tokenBytes, err := base64.RawURLEncoding.DecodeString(created.Token)
		if err != nil || len(tokenBytes) != 32 {
			t.Fatalf("token decodes to %d bytes, err %v", len(tokenBytes), err)
		}
		if seenIDs[created.ID] || seenTokens[created.Token] || created.ID == created.Token {
			t.Fatalf("duplicate or dependent identity: %q %q", created.ID, created.Token)
		}
		seenIDs[created.ID] = true
		seenTokens[created.Token] = true
	}
}

func TestCollisionsRetryUpToEightAttempts(t *testing.T) {
	t.Parallel()
	clock := &fakeClock{times: []time.Time{time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}}
	ids := &scriptedGenerator{values: []string{"same-id", "same-id", "fresh-id"}}
	tokens := &scriptedGenerator{values: []string{"token-1", "token-2", "fresh-token"}}
	storeUnderTest := memory.New(config.Defaults(), memory.WithClock(clock), memory.WithIDGenerator(ids.Next), memory.WithTokenGenerator(tokens.Next))
	if _, err := storeUnderTest.CreateInvitation(fixedInput()); err != nil {
		t.Fatal(err)
	}
	created, err := storeUnderTest.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "fresh-id" || created.Token != "fresh-token" {
		t.Fatalf("collision result = %q %q", created.ID, created.Token)
	}
	if ids.calls != 3 || tokens.calls != 3 {
		t.Fatalf("generator calls = %d %d, want 3 3", ids.calls, tokens.calls)
	}
	if list, err := storeUnderTest.ListInvitations(); err != nil || len(list) != 2 {
		t.Fatalf("invitations = %v, err %v, want 2", list, err)
	}
}

func TestTokenCollisionRetainsOriginalMapping(t *testing.T) {
	t.Parallel()
	ids := &scriptedGenerator{values: []string{"id-1", "id-2", "id-2"}}
	tokens := &scriptedGenerator{values: []string{"same-token", "same-token", "fresh-token"}}
	storeUnderTest := newTestStore(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC), ids, tokens)
	first, err := storeUnderTest.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	second, err := storeUnderTest.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	if second.Token != "fresh-token" || second.ID != "id-2" {
		t.Fatalf("second = %q %q", second.ID, second.Token)
	}
	byOld, err := storeUnderTest.GetPublicInvitation(first.Token)
	if err != nil {
		t.Fatal(err)
	}
	if byOld.Revision != 1 {
		t.Fatalf("old token response = %+v", byOld)
	}
}

func TestCollisionExhaustionAndEntropyFailureDoNotWrite(t *testing.T) {
	t.Parallel()
	t.Run("collision exhaustion", func(t *testing.T) {
		t.Parallel()
		ids := &scriptedGenerator{values: []string{"same", "same", "same", "same", "same", "same", "same", "same", "same"}}
		storeUnderTest := memory.New(config.Defaults(), memory.WithIDGenerator(ids.Next), memory.WithTokenGenerator(func() (string, error) { return "tok", nil }))
		if _, err := storeUnderTest.CreateInvitation(fixedInput()); err != nil {
			t.Fatal(err)
		}
		ids.values = []string{"same", "same", "same", "same", "same", "same", "same", "same"}
		_, err := storeUnderTest.CreateInvitation(fixedInput())
		if !errors.Is(err, store.ErrInternal) {
			t.Fatalf("exhaustion error = %v, want ErrInternal", err)
		}
		if list, err := storeUnderTest.ListInvitations(); err != nil || len(list) != 1 {
			t.Fatalf("exhaustion wrote invitations: %v %v", list, err)
		}
		if strings.Contains(err.Error(), "same") || strings.Contains(err.Error(), "tok") {
			t.Fatalf("error leaks details: %q", err.Error())
		}
	})
	t.Run("id entropy failure", func(t *testing.T) {
		t.Parallel()
		ids := &scriptedGenerator{err: errors.New("entropy source unavailable secret-token")}
		storeUnderTest := newTestStore(time.Now(), ids, &scriptedGenerator{values: []string{"secret-token"}})
		_, err := storeUnderTest.CreateInvitation(fixedInput())
		if !errors.Is(err, store.ErrInternal) {
			t.Fatalf("entropy error = %v, want ErrInternal", err)
		}
		if strings.Contains(err.Error(), "secret-token") || strings.Contains(err.Error(), "entropy") {
			t.Fatalf("error leaks details: %q", err.Error())
		}
		if list, err := storeUnderTest.ListInvitations(); err != nil || len(list) != 0 {
			t.Fatalf("entropy failure wrote invitations: %v %v", list, err)
		}
	})
	t.Run("token entropy failure", func(t *testing.T) {
		t.Parallel()
		storeUnderTest := newTestStore(time.Now(), &scriptedGenerator{values: []string{"id-1"}}, &scriptedGenerator{err: errors.New("secret entropy")})
		_, err := storeUnderTest.CreateInvitation(fixedInput())
		if !errors.Is(err, store.ErrInternal) {
			t.Fatalf("entropy error = %v, want ErrInternal", err)
		}
		if list, err := storeUnderTest.ListInvitations(); err != nil || len(list) != 0 {
			t.Fatalf("entropy failure wrote invitations: %v %v", list, err)
		}
	})
}

func TestPublicInvitationWindowAndRevokedLookup(t *testing.T) {
	t.Parallel()
	// 22:30 UTC on Dec 19 is already Dec 20 in Europe/Moscow.
	clock := &fakeClock{times: []time.Time{time.Date(2026, 12, 19, 22, 30, 0, 0, time.UTC)}}
	ids := &scriptedGenerator{values: []string{"id-1"}}
	tokens := &scriptedGenerator{values: []string{"token-1"}}
	storeUnderTest := memory.New(config.Defaults(), memory.WithClock(clock), memory.WithIDGenerator(ids.Next), memory.WithTokenGenerator(tokens.Next))
	created, err := storeUnderTest.CreateInvitation(fixedInput())
	if err != nil {
		t.Fatal(err)
	}
	public, err := storeUnderTest.GetPublicInvitation(created.Token)
	if err != nil {
		t.Fatal(err)
	}
	if public.OwnerTimeZone != "Europe/Moscow" || public.StartGridMinutes != 15 || public.Revision != 1 {
		t.Fatalf("public metadata = %+v", public)
	}
	if public.BookingWindow.StartDate != "2026-12-20" || public.BookingWindow.EndDate != "2027-01-02" {
		t.Fatalf("window = %+v", public.BookingWindow)
	}
	if public.Description != nil {
		t.Fatalf("description = %v, want nil", public.Description)
	}

	revoked, err := storeUnderTest.RevokeInvitation(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if revoked.Status != domain.StatusRevoked || revoked.Revision != 2 {
		t.Fatalf("revoked = %+v", revoked)
	}
	if revoked.RevokedAt == nil || !revoked.UpdatedAt.Equal(*revoked.RevokedAt) {
		t.Fatalf("revoked timestamps = %+v", revoked)
	}
	if _, err := storeUnderTest.GetPublicInvitation(created.Token); !errors.Is(err, domain.ErrInvitationRevoked) {
		t.Fatalf("revoked public lookup error = %v", err)
	}
	repeat, err := storeUnderTest.RevokeInvitation(created.ID)
	if err != nil || repeat.Revision != 2 || !repeat.UpdatedAt.Equal(revoked.UpdatedAt) {
		t.Fatalf("repeat revoke = %+v, %v", repeat, err)
	}
	if _, err := storeUnderTest.RevokeInvitation("missing"); !errors.Is(err, domain.ErrInvitationNotFound) {
		t.Fatalf("missing revoke error = %v", err)
	}
}
