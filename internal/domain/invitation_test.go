package domain_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
)

func strptr(value string) *string { return &value }

func TestValidateCreateInvitationNormalizesValidInput(t *testing.T) {
	t.Parallel()
	input := domain.CreateInvitationInput{
		Name:                   "  Встреча  с  командой  ",
		Description:            strptr("  Строка 1\nСтрока 2  "),
		DurationsMinutes:       []int{90, 30, 60},
		Formats:                []domain.Format{domain.FormatOnline, domain.FormatOffline},
		DefaultOfflineLocation: strptr("  Офис  "),
		OwnerPhone:             strptr("  +79991234567  "),
	}
	normalized, err := domain.ValidateCreateInvitation(input, domain.ValidationLimits{StartGridMinutes: 15, LocationMaxCodePoints: 250})
	if err != nil {
		t.Fatal(err)
	}
	if normalized.Name != "Встреча  с  командой" {
		t.Fatalf("name = %q", normalized.Name)
	}
	if normalized.Description == nil || *normalized.Description != "Строка 1\nСтрока 2" {
		t.Fatalf("description = %v", normalized.Description)
	}
	if normalized.DefaultOfflineLocation == nil || *normalized.DefaultOfflineLocation != "Офис" {
		t.Fatalf("default location = %v", normalized.DefaultOfflineLocation)
	}
	if normalized.OwnerPhone == nil || *normalized.OwnerPhone != "+79991234567" {
		t.Fatalf("owner phone = %v", normalized.OwnerPhone)
	}
	if !reflect.DeepEqual(normalized.DurationsMinutes, []int{30, 60, 90}) {
		t.Fatalf("durations = %v", normalized.DurationsMinutes)
	}
	if !reflect.DeepEqual(normalized.Formats, []domain.Format{domain.FormatOffline, domain.FormatOnline}) {
		t.Fatalf("formats = %v", normalized.Formats)
	}
}

func TestValidateCreateInvitationFieldRules(t *testing.T) {
	t.Parallel()
	limits := domain.ValidationLimits{StartGridMinutes: 15, LocationMaxCodePoints: 250}
	base := func() domain.CreateInvitationInput {
		return domain.CreateInvitationInput{Name: "Встреча", DurationsMinutes: []int{30}, Formats: []domain.Format{domain.FormatOffline}}
	}
	tests := []struct {
		name   string
		mutate func(*domain.CreateInvitationInput)
		limits domain.ValidationLimits
		want   []domain.FieldError
	}{
		{"missing name", func(in *domain.CreateInvitationInput) { in.Name = "" }, limits, []domain.FieldError{{Path: "/name", Code: "required"}}},
		{"whitespace name", func(in *domain.CreateInvitationInput) { in.Name = " \t " }, limits, []domain.FieldError{{Path: "/name", Code: "required"}}},
		{"newline name", func(in *domain.CreateInvitationInput) { in.Name = "One\nTwo" }, limits, []domain.FieldError{{Path: "/name", Code: "invalid"}}},
		{"carriage return name", func(in *domain.CreateInvitationInput) { in.Name = "One\rTwo" }, limits, []domain.FieldError{{Path: "/name", Code: "invalid"}}},
		{"100 code point name", func(in *domain.CreateInvitationInput) { in.Name = strings.Repeat("😀", 100) }, limits, nil},
		{"101 code point name", func(in *domain.CreateInvitationInput) { in.Name = strings.Repeat("😀", 101) }, limits, []domain.FieldError{{Path: "/name", Code: "too_long"}}},
		{"250 code point description", func(in *domain.CreateInvitationInput) { in.Description = strptr(strings.Repeat("ж", 250)) }, limits, nil},
		{"251 code point description", func(in *domain.CreateInvitationInput) { in.Description = strptr(strings.Repeat("ж", 251)) }, limits, []domain.FieldError{{Path: "/description", Code: "too_long"}}},
		{"blank optional description omitted", func(in *domain.CreateInvitationInput) { in.Description = strptr("   \n ") }, limits, nil},
		{"missing durations", func(in *domain.CreateInvitationInput) { in.DurationsMinutes = nil }, limits, []domain.FieldError{{Path: "/durationsMinutes", Code: "required"}}},
		{"empty durations", func(in *domain.CreateInvitationInput) { in.DurationsMinutes = []int{} }, limits, []domain.FieldError{{Path: "/durationsMinutes", Code: "required"}}},
		{"zero duration", func(in *domain.CreateInvitationInput) { in.DurationsMinutes = []int{0} }, limits, []domain.FieldError{{Path: "/durationsMinutes/0", Code: "out_of_range"}}},
		{"negative duration", func(in *domain.CreateInvitationInput) { in.DurationsMinutes = []int{-15} }, limits, []domain.FieldError{{Path: "/durationsMinutes/0", Code: "out_of_range"}}},
		{"off grid duration", func(in *domain.CreateInvitationInput) { in.DurationsMinutes = []int{20} }, limits, []domain.FieldError{{Path: "/durationsMinutes/0", Code: "invalid"}}},
		{"duplicate duration", func(in *domain.CreateInvitationInput) { in.DurationsMinutes = []int{30, 60, 30} }, limits, []domain.FieldError{{Path: "/durationsMinutes/2", Code: "duplicate"}}},
		{"missing formats", func(in *domain.CreateInvitationInput) { in.Formats = nil }, limits, []domain.FieldError{{Path: "/formats", Code: "required"}}},
		{"empty formats", func(in *domain.CreateInvitationInput) { in.Formats = []domain.Format{} }, limits, []domain.FieldError{{Path: "/formats", Code: "required"}}},
		{"invalid format", func(in *domain.CreateInvitationInput) { in.Formats = []domain.Format{"video"} }, limits, []domain.FieldError{{Path: "/formats/0", Code: "invalid"}}},
		{"duplicate format", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOffline, domain.FormatOffline}
		}, limits, []domain.FieldError{{Path: "/formats/1", Code: "duplicate"}}},
		{"offline location limit", func(in *domain.CreateInvitationInput) { in.DefaultOfflineLocation = strptr(strings.Repeat("a", 6)) }, domain.ValidationLimits{StartGridMinutes: 15, LocationMaxCodePoints: 5}, []domain.FieldError{{Path: "/defaultOfflineLocation", Code: "too_long"}}},
		{"location without offline", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOnline}
			in.OwnerPhone = strptr("+79991234567")
			in.DefaultOfflineLocation = strptr("Офис")
		}, limits, []domain.FieldError{{Path: "/defaultOfflineLocation", Code: "not_allowed"}}},
		{"blank location without offline", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOnline}
			in.OwnerPhone = strptr("+79991234567")
			in.DefaultOfflineLocation = strptr("  ")
		}, limits, []domain.FieldError{{Path: "/defaultOfflineLocation", Code: "not_allowed"}}},
		{"blank phone without online", func(in *domain.CreateInvitationInput) { in.OwnerPhone = strptr("") }, limits, []domain.FieldError{{Path: "/ownerPhone", Code: "not_allowed"}}},
		{"online requires phone", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOnline}
		}, limits, []domain.FieldError{{Path: "/ownerPhone", Code: "required"}}},
		{"online blank phone", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOnline}
			in.OwnerPhone = strptr("   ")
		}, limits, []domain.FieldError{{Path: "/ownerPhone", Code: "required"}}},
		{"phone without online", func(in *domain.CreateInvitationInput) {
			in.OwnerPhone = strptr("+79991234567")
		}, limits, []domain.FieldError{{Path: "/ownerPhone", Code: "not_allowed"}}},
		{"local phone rejected", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOnline}
			in.OwnerPhone = strptr("89991234567")
		}, limits, []domain.FieldError{{Path: "/ownerPhone", Code: "invalid"}}},
		{"formatted phone rejected", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOnline}
			in.OwnerPhone = strptr("+7 999 123-45-67")
		}, limits, []domain.FieldError{{Path: "/ownerPhone", Code: "invalid"}}},
		{"short E164 rejected", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOnline}
			in.OwnerPhone = strptr("+1234567")
		}, limits, []domain.FieldError{{Path: "/ownerPhone", Code: "invalid"}}},
		{"long E164 rejected", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOnline}
			in.OwnerPhone = strptr("+1234567890123456")
		}, limits, []domain.FieldError{{Path: "/ownerPhone", Code: "invalid"}}},
		{"minimum E164 accepted", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOnline}
			in.OwnerPhone = strptr("+12345678")
		}, limits, nil},
		{"maximum E164 accepted", func(in *domain.CreateInvitationInput) {
			in.Formats = []domain.Format{domain.FormatOnline}
			in.OwnerPhone = strptr("+123456789012345")
		}, limits, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			input := base()
			tt.mutate(&input)
			normalized, err := domain.ValidateCreateInvitation(input, tt.limits)
			if tt.want == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if normalized.Name == "" {
					t.Fatal("normalized input was not returned")
				}
				return
			}
			var validation *domain.ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("error = %v, want ValidationError", err)
			}
			if !reflect.DeepEqual(validation.Fields, tt.want) {
				t.Fatalf("fields = %+v, want %+v", validation.Fields, tt.want)
			}
		})
	}
}

func TestValidateCreateInvitationCollectsAllErrorsSorted(t *testing.T) {
	t.Parallel()
	input := domain.CreateInvitationInput{
		Name:             strings.Repeat("x", 101),
		Description:      strptr(strings.Repeat("y", 251)),
		DurationsMinutes: []int{0, 20},
		Formats:          []domain.Format{domain.FormatOnline},
		OwnerPhone:       strptr("8-999"),
	}
	_, err := domain.ValidateCreateInvitation(input, domain.ValidationLimits{StartGridMinutes: 15, LocationMaxCodePoints: 250})
	var validation *domain.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("error = %v, want ValidationError", err)
	}
	want := []domain.FieldError{
		{Path: "/description", Code: "too_long"},
		{Path: "/durationsMinutes/0", Code: "out_of_range"},
		{Path: "/durationsMinutes/1", Code: "invalid"},
		{Path: "/name", Code: "too_long"},
		{Path: "/ownerPhone", Code: "invalid"},
	}
	if !reflect.DeepEqual(validation.Fields, want) {
		t.Fatalf("fields = %+v, want %+v", validation.Fields, want)
	}
}

func TestInvitationCloneDetachesSlicesAndPointers(t *testing.T) {
	t.Parallel()
	description := "Описание"
	location := "Офис"
	phone := "+79991234567"
	invitation := domain.Invitation{
		Description:            &description,
		DurationsMinutes:       []int{30, 60},
		Formats:                []domain.Format{domain.FormatOffline, domain.FormatOnline},
		DefaultOfflineLocation: &location,
		OwnerPhone:             &phone,
	}
	clone := invitation.Clone()
	clone.DurationsMinutes[0] = 15
	clone.Formats[0] = domain.FormatOnline
	*clone.Description = "Другое"
	*clone.DefaultOfflineLocation = "Дом"
	*clone.OwnerPhone = "+70000000000"
	if invitation.DurationsMinutes[0] != 30 || invitation.Formats[0] != domain.FormatOffline {
		t.Fatalf("slices were shared: %+v", invitation)
	}
	if *invitation.Description != "Описание" || *invitation.DefaultOfflineLocation != "Офис" || *invitation.OwnerPhone != "+79991234567" {
		t.Fatalf("pointers were shared: %+v", invitation)
	}
	if invitation.PublicPath() != "/i/"+invitation.Token {
		t.Fatalf("public path = %q", invitation.PublicPath())
	}
}
