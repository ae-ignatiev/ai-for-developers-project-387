package memory_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/config"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
)

func TestStoreUpdateInvitationFullReplacementAndNoOp(t *testing.T) {
	t.Parallel()
	createdAt := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	editedAt := time.Date(2026, 12, 20, 9, 30, 0, 0, time.UTC)
	noOpAt := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	clock := &fakeClock{times: []time.Time{createdAt, editedAt, noOpAt}}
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

	replacement := domain.UpdateInvitationInput{
		ExpectedRevision: created.Revision,
		InvitationParameters: domain.InvitationParameters{
			Name:                   "  Другое имя  ",
			Description:            nil,
			DurationsMinutes:       []int{15, 45},
			Formats:                []domain.Format{domain.FormatOffline},
			DefaultOfflineLocation: strptr("  Дома  "),
			OwnerPhone:             nil,
		},
	}
	updated, err := storeUnderTest.UpdateInvitation(created.ID, replacement)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Revision != 2 {
		t.Fatalf("revision = %d, want 2", updated.Revision)
	}
	if updated.ID != created.ID || updated.Token != created.Token || updated.PublicPath() != created.PublicPath() {
		t.Fatalf("identity changed: %+v", updated)
	}
	if !updated.CreatedAt.Equal(createdAt) || !updated.UpdatedAt.Equal(editedAt) {
		t.Fatalf("timestamps = %v / %v", updated.CreatedAt, updated.UpdatedAt)
	}
	if updated.Status != domain.StatusActive || updated.RevokedAt != nil {
		t.Fatalf("status = %s revokedAt = %v", updated.Status, updated.RevokedAt)
	}
	if updated.Name != "Другое имя" || updated.Description != nil || updated.OwnerPhone != nil {
		t.Fatalf("replaced scalar fields = %+v", updated)
	}
	if updated.DefaultOfflineLocation == nil || *updated.DefaultOfflineLocation != "Дома" {
		t.Fatalf("location = %v", updated.DefaultOfflineLocation)
	}
	if !reflect.DeepEqual(updated.DurationsMinutes, []int{15, 45}) {
		t.Fatalf("durations = %v", updated.DurationsMinutes)
	}
	if !reflect.DeepEqual(updated.Formats, []domain.Format{domain.FormatOffline}) {
		t.Fatalf("formats = %v", updated.Formats)
	}

	// A no-op save still performs a full replacement and increments revision.
	replacement.ExpectedRevision = updated.Revision
	repeat, err := storeUnderTest.UpdateInvitation(created.ID, replacement)
	if err != nil {
		t.Fatal(err)
	}
	if repeat.Revision != 3 {
		t.Fatalf("no-op revision = %d, want 3", repeat.Revision)
	}
	if !repeat.UpdatedAt.Equal(noOpAt) {
		t.Fatalf("no-op updatedAt = %v, want %v", repeat.UpdatedAt, noOpAt)
	}
	if !reflect.DeepEqual(repeat.DurationsMinutes, []int{15, 45}) {
		t.Fatalf("no-op durations = %v", repeat.DurationsMinutes)
	}
	if clock.calls != 3 {
		t.Fatalf("clock calls = %d, want 3 (create, edit, no-op)", clock.calls)
	}

	public, err := storeUnderTest.GetPublicInvitation("token-1")
	if err != nil {
		t.Fatal(err)
	}
	if public.Revision != 3 || !reflect.DeepEqual(public.Formats, []domain.Format{domain.FormatOffline}) {
		t.Fatalf("public after edit = %+v", public)
	}
	if public.OwnerPhone != nil || public.DefaultOfflineLocation == nil || *public.DefaultOfflineLocation != "Дома" {
		t.Fatalf("public replaced fields = %+v", public)
	}
	if public.Description != nil {
		t.Fatalf("cleared description survived in public view: %v", public.Description)
	}
}

func TestStoreUpdateInvitationRejectsWithoutChangingState(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	valid := func(revision int) domain.UpdateInvitationInput {
		return domain.UpdateInvitationInput{
			ExpectedRevision: revision,
			InvitationParameters: domain.InvitationParameters{
				Name:             "Новое имя",
				DurationsMinutes: []int{30},
				Formats:          []domain.Format{domain.FormatOffline},
			},
		}
	}
	t.Run("invalid replacement changes nothing", func(t *testing.T) {
		t.Parallel()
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
		bad := valid(created.Revision)
		bad.Name = ""
		bad.DurationsMinutes = []int{20}
		bad.ExpectedRevision = 0
		if _, err := storeUnderTest.UpdateInvitation(created.ID, bad); err == nil {
			t.Fatal("invalid replacement succeeded")
		} else {
			var validation *domain.ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("error = %v, want ValidationError", err)
			}
		}
		stored, err := storeUnderTest.GetInvitation(created.ID)
		if err != nil {
			t.Fatal(err)
		}
		if stored.Revision != 1 || !stored.UpdatedAt.Equal(now) || stored.Name != created.Name {
			t.Fatalf("invalid replacement changed state: %+v", stored)
		}
		if clock.calls != 1 {
			t.Fatalf("clock calls = %d, want 1 (create only)", clock.calls)
		}
	})
	t.Run("stale revision changes nothing", func(t *testing.T) {
		t.Parallel()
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
		stale := valid(created.Revision + 7)
		if _, err := storeUnderTest.UpdateInvitation(created.ID, stale); !errors.Is(err, domain.ErrInvitationStale) {
			t.Fatalf("error = %v, want ErrInvitationStale", err)
		}
		stored, err := storeUnderTest.GetInvitation(created.ID)
		if err != nil {
			t.Fatal(err)
		}
		if stored.Revision != 1 || !stored.UpdatedAt.Equal(now) {
			t.Fatalf("stale replacement changed state: %+v", stored)
		}
	})
	t.Run("revoked invitation cannot be edited", func(t *testing.T) {
		t.Parallel()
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
		revoked, err := storeUnderTest.RevokeInvitation(created.ID)
		if err != nil {
			t.Fatal(err)
		}
		// Revocation wins over a stale revision, matching the write precedence.
		if _, err := storeUnderTest.UpdateInvitation(created.ID, valid(revoked.Revision+5)); !errors.Is(err, domain.ErrInvitationRevoked) {
			t.Fatalf("error = %v, want ErrInvitationRevoked", err)
		}
		stored, err := storeUnderTest.GetInvitation(created.ID)
		if err != nil {
			t.Fatal(err)
		}
		if stored.Revision != 2 || stored.Status != domain.StatusRevoked {
			t.Fatalf("edit changed revoked state: %+v", stored)
		}
	})
	t.Run("missing invitation is not found", func(t *testing.T) {
		t.Parallel()
		storeUnderTest := memory.New(
			config.Defaults(),
			memory.WithClock(&fakeClock{times: []time.Time{now}}),
			memory.WithIDGenerator((&scriptedGenerator{values: []string{"id-1"}}).Next),
			memory.WithTokenGenerator((&scriptedGenerator{values: []string{"token-1"}}).Next),
		)
		if _, err := storeUnderTest.UpdateInvitation("missing", valid(1)); !errors.Is(err, domain.ErrInvitationNotFound) {
			t.Fatalf("error = %v, want ErrInvitationNotFound", err)
		}
	})
}

func TestStoreUpdateInvitationDetachesValuesAndKeepsTokenIndex(t *testing.T) {
	t.Parallel()
	clock := &fakeClock{times: []time.Time{time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}}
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
	description := "Описание"
	input := domain.UpdateInvitationInput{
		ExpectedRevision: created.Revision,
		InvitationParameters: domain.InvitationParameters{
			Name:                   "Встреча",
			Description:            &description,
			DurationsMinutes:       []int{30, 60},
			Formats:                []domain.Format{domain.FormatOffline, domain.FormatOnline},
			DefaultOfflineLocation: strptr("Офис"),
			OwnerPhone:             strptr("+79991234567"),
		},
	}
	updated, err := storeUnderTest.UpdateInvitation(created.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	input.DurationsMinutes[0] = 999
	input.Formats[0] = "changed"
	*input.Description = "changed"
	*input.DefaultOfflineLocation = "changed"
	*input.OwnerPhone = "changed"

	stored, err := storeUnderTest.GetInvitation(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.DurationsMinutes[0] != 30 || stored.Formats[0] != domain.FormatOffline {
		t.Fatalf("store mutated through input slices: %+v", stored)
	}
	if *stored.Description != "Описание" || *stored.DefaultOfflineLocation != "Офис" || *stored.OwnerPhone != "+79991234567" {
		t.Fatalf("store mutated through input pointers: %+v", stored)
	}
	updated.Description = nil
	updated.DurationsMinutes[0] = 15
	again, err := storeUnderTest.GetInvitation(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Description == nil || *again.Description != "Описание" || again.DurationsMinutes[0] != 30 {
		t.Fatalf("store mutated through returned value: %+v", again)
	}

	public, err := storeUnderTest.GetPublicInvitation(created.Token)
	if err != nil {
		t.Fatalf("token index lost after edit: %v", err)
	}
	if public.Revision != again.Revision {
		t.Fatalf("public revision = %d, want %d", public.Revision, again.Revision)
	}
}
