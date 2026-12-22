package domain_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
)

func validUpdateInput() domain.UpdateInvitationInput {
	return domain.UpdateInvitationInput{
		ExpectedRevision: 1,
		InvitationParameters: domain.InvitationParameters{
			Name:                   "  Обновлённое название  ",
			Description:            strptr("  Новое описание  "),
			DurationsMinutes:       []int{90, 30},
			Formats:                []domain.Format{domain.FormatOnline, domain.FormatOffline},
			DefaultOfflineLocation: strptr("  Переговорная  "),
			OwnerPhone:             strptr("  +79991234567  "),
		},
	}
}

func TestValidateUpdateInvitationNormalizesFullReplacement(t *testing.T) {
	t.Parallel()
	normalized, err := domain.ValidateUpdateInvitation(validUpdateInput(), domain.ValidationLimits{StartGridMinutes: 15, LocationMaxCodePoints: 250})
	if err != nil {
		t.Fatal(err)
	}
	if normalized.ExpectedRevision != 1 {
		t.Fatalf("expectedRevision = %d", normalized.ExpectedRevision)
	}
	if normalized.Name != "Обновлённое название" {
		t.Fatalf("name = %q", normalized.Name)
	}
	if normalized.Description == nil || *normalized.Description != "Новое описание" {
		t.Fatalf("description = %v", normalized.Description)
	}
	if normalized.DefaultOfflineLocation == nil || *normalized.DefaultOfflineLocation != "Переговорная" {
		t.Fatalf("location = %v", normalized.DefaultOfflineLocation)
	}
	if normalized.OwnerPhone == nil || *normalized.OwnerPhone != "+79991234567" {
		t.Fatalf("ownerPhone = %v", normalized.OwnerPhone)
	}
	if !reflect.DeepEqual(normalized.DurationsMinutes, []int{30, 90}) {
		t.Fatalf("durations = %v", normalized.DurationsMinutes)
	}
	if !reflect.DeepEqual(normalized.Formats, []domain.Format{domain.FormatOffline, domain.FormatOnline}) {
		t.Fatalf("formats = %v", normalized.Formats)
	}
}

func TestValidateUpdateInvitationValidatesEveryReplacementField(t *testing.T) {
	t.Parallel()
	limits := domain.ValidationLimits{StartGridMinutes: 15, LocationMaxCodePoints: 250}
	tests := []struct {
		name   string
		limits domain.ValidationLimits
		mutate func(*domain.UpdateInvitationInput)
		want   []domain.FieldError
	}{
		{
			name:   "missing expected revision",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.ExpectedRevision = 0 },
			want:   []domain.FieldError{{Path: "/expectedRevision", Code: "out_of_range"}},
		},
		{
			name:   "negative expected revision",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.ExpectedRevision = -1 },
			want:   []domain.FieldError{{Path: "/expectedRevision", Code: "out_of_range"}},
		},
		{
			name:   "missing name",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.Name = "  " },
			want:   []domain.FieldError{{Path: "/name", Code: "required"}},
		},
		{
			name:   "invalid name newline",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.Name = "One\rTwo" },
			want:   []domain.FieldError{{Path: "/name", Code: "invalid"}},
		},
		{
			name:   "too long description",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.Description = strptr(strings.Repeat("ж", 251)) },
			want:   []domain.FieldError{{Path: "/description", Code: "too_long"}},
		},
		{
			name:   "empty durations",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.DurationsMinutes = []int{} },
			want:   []domain.FieldError{{Path: "/durationsMinutes", Code: "required"}},
		},
		{
			name:   "duplicate duration",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.DurationsMinutes = []int{30, 30} },
			want:   []domain.FieldError{{Path: "/durationsMinutes/1", Code: "duplicate"}},
		},
		{
			name:   "location without offline",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.Formats = []domain.Format{domain.FormatOnline} },
			want:   []domain.FieldError{{Path: "/defaultOfflineLocation", Code: "not_allowed"}},
		},
		{
			name:   "location too long",
			limits: domain.ValidationLimits{StartGridMinutes: 15, LocationMaxCodePoints: 5},
			mutate: func(in *domain.UpdateInvitationInput) {
				in.DefaultOfflineLocation = strptr("Очень длинное")
			},
			want: []domain.FieldError{{Path: "/defaultOfflineLocation", Code: "too_long"}},
		},
		{
			name:   "empty formats",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.Formats = nil },
			want: []domain.FieldError{
				{Path: "/defaultOfflineLocation", Code: "not_allowed"},
				{Path: "/formats", Code: "required"},
				{Path: "/ownerPhone", Code: "not_allowed"},
			},
		},
		{
			name:   "online requires phone",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.OwnerPhone = nil },
			want:   []domain.FieldError{{Path: "/ownerPhone", Code: "required"}},
		},
		{
			name:   "phone without online",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.Formats = []domain.Format{domain.FormatOffline} },
			want:   []domain.FieldError{{Path: "/ownerPhone", Code: "not_allowed"}},
		},
		{
			name:   "invalid phone",
			limits: limits,
			mutate: func(in *domain.UpdateInvitationInput) { in.OwnerPhone = strptr("8 999 123-45-67") },
			want:   []domain.FieldError{{Path: "/ownerPhone", Code: "invalid"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			input := validUpdateInput()
			tt.mutate(&input)
			normalized, err := domain.ValidateUpdateInvitation(input, tt.limits)
			var validation *domain.ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("error = %v, want ValidationError", err)
			}
			if !reflect.DeepEqual(validation.Fields, tt.want) {
				t.Fatalf("fields = %+v, want %+v", validation.Fields, tt.want)
			}
			if !reflect.DeepEqual(normalized, domain.UpdateInvitationInput{}) {
				t.Fatalf("rejected input returned normalized value: %+v", normalized)
			}
		})
	}
}

func TestValidateUpdateInvitationCollectsAndSortsAllErrors(t *testing.T) {
	t.Parallel()
	input := validUpdateInput()
	input.ExpectedRevision = 0
	input.Name = ""
	input.Description = strptr(strings.Repeat("x", 251))
	input.DurationsMinutes = []int{0}
	input.Formats = []domain.Format{domain.FormatOnline}
	input.OwnerPhone = strptr("bad")
	_, err := domain.ValidateUpdateInvitation(input, domain.ValidationLimits{StartGridMinutes: 15, LocationMaxCodePoints: 250})
	var validation *domain.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("error = %v, want ValidationError", err)
	}
	want := []domain.FieldError{
		{Path: "/defaultOfflineLocation", Code: "not_allowed"},
		{Path: "/description", Code: "too_long"},
		{Path: "/durationsMinutes/0", Code: "out_of_range"},
		{Path: "/expectedRevision", Code: "out_of_range"},
		{Path: "/name", Code: "required"},
		{Path: "/ownerPhone", Code: "invalid"},
	}
	if !reflect.DeepEqual(validation.Fields, want) {
		t.Fatalf("fields = %+v, want %+v", validation.Fields, want)
	}
}
