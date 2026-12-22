// Package domain holds the booking vocabulary, validation, and time rules.
package domain

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

type Format string

const (
	FormatOffline Format = "offline"
	FormatOnline  Format = "online"
)

type InvitationStatus string

const (
	StatusActive  InvitationStatus = "active"
	StatusRevoked InvitationStatus = "revoked"
)

const (
	FieldRequired   = "required"
	FieldInvalid    = "invalid"
	FieldTooShort   = "too_short"
	FieldTooLong    = "too_long"
	FieldDuplicate  = "duplicate"
	FieldNotAllowed = "not_allowed"
	FieldOutOfRange = "out_of_range"
)

var (
	ErrInvitationNotFound = errors.New("invitation not found")
	ErrInvitationRevoked  = errors.New("invitation revoked")
)

var e164Pattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

type FieldError struct {
	Path string
	Code string
}

type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

type Invitation struct {
	ID                     string
	Token                  string
	Status                 InvitationStatus
	Revision               int
	Name                   string
	Description            *string
	DurationsMinutes       []int
	Formats                []Format
	DefaultOfflineLocation *string
	OwnerPhone             *string
	CreatedAt              time.Time
	UpdatedAt              time.Time
	RevokedAt              *time.Time
}

func (i Invitation) PublicPath() string {
	return "/i/" + i.Token
}

func (i Invitation) Clone() Invitation {
	clone := i
	clone.DurationsMinutes = append([]int(nil), i.DurationsMinutes...)
	clone.Formats = append([]Format(nil), i.Formats...)
	clone.Description = cloneString(i.Description)
	clone.DefaultOfflineLocation = cloneString(i.DefaultOfflineLocation)
	clone.OwnerPhone = cloneString(i.OwnerPhone)
	if i.RevokedAt != nil {
		revokedAt := *i.RevokedAt
		clone.RevokedAt = &revokedAt
	}
	return clone
}

type CreateInvitationInput = InvitationParameters

type InvitationParameters struct {
	Name                   string
	Description            *string
	DurationsMinutes       []int
	Formats                []Format
	DefaultOfflineLocation *string
	OwnerPhone             *string
}

type ValidationLimits struct {
	StartGridMinutes      int
	LocationMaxCodePoints int
}

type BookingWindow struct {
	StartDate string
	EndDate   string
}

type PublicInvitation struct {
	Revision               int
	Description            *string
	DurationsMinutes       []int
	Formats                []Format
	DefaultOfflineLocation *string
	OwnerPhone             *string
	OwnerTimeZone          string
	BookingWindow          BookingWindow
	StartGridMinutes       int
}

// ValidateCreateInvitation trims, normalizes, and validates all Invitation
// fields, returning every known field error in one deterministic pass.
func ValidateCreateInvitation(in CreateInvitationInput, limits ValidationLimits) (CreateInvitationInput, error) {
	var errs []FieldError
	add := func(path, code string) {
		errs = append(errs, FieldError{Path: path, Code: code})
	}
	out := CreateInvitationInput{}

	rawName := in.Name
	if strings.ContainsAny(rawName, "\r\n") {
		add("/name", FieldInvalid)
	}
	name := strings.TrimSpace(rawName)
	switch {
	case name == "":
		add("/name", FieldRequired)
	case utf8.RuneCountInString(name) > 100:
		add("/name", FieldTooLong)
	}
	out.Name = name

	if in.Description != nil {
		description := strings.TrimSpace(*in.Description)
		if description != "" {
			if utf8.RuneCountInString(description) > 250 {
				add("/description", FieldTooLong)
			}
			out.Description = &description
		}
	}

	if len(in.DurationsMinutes) == 0 {
		add("/durationsMinutes", FieldRequired)
	}
	seenDurations := make(map[int]bool, len(in.DurationsMinutes))
	for index, duration := range in.DurationsMinutes {
		path := fmt.Sprintf("/durationsMinutes/%d", index)
		switch {
		case duration <= 0:
			add(path, FieldOutOfRange)
		case limits.StartGridMinutes <= 0 || duration%limits.StartGridMinutes != 0:
			add(path, FieldInvalid)
		}
		if seenDurations[duration] {
			add(path, FieldDuplicate)
		}
		seenDurations[duration] = true
	}
	out.DurationsMinutes = append([]int(nil), in.DurationsMinutes...)
	sort.Ints(out.DurationsMinutes)

	hasOffline := false
	hasOnline := false
	if len(in.Formats) == 0 {
		add("/formats", FieldRequired)
	}
	seenFormats := make(map[Format]bool, len(in.Formats))
	for index, format := range in.Formats {
		path := fmt.Sprintf("/formats/%d", index)
		switch format {
		case FormatOffline:
			hasOffline = true
		case FormatOnline:
			hasOnline = true
		default:
			add(path, FieldInvalid)
		}
		if seenFormats[format] {
			add(path, FieldDuplicate)
		}
		seenFormats[format] = true
	}
	out.Formats = make([]Format, 0, 2)
	if hasOffline {
		out.Formats = append(out.Formats, FormatOffline)
	}
	if hasOnline {
		out.Formats = append(out.Formats, FormatOnline)
	}

	if in.DefaultOfflineLocation != nil {
		location := strings.TrimSpace(*in.DefaultOfflineLocation)
		switch {
		case !hasOffline:
			add("/defaultOfflineLocation", FieldNotAllowed)
		case location != "" && (limits.LocationMaxCodePoints <= 0 || utf8.RuneCountInString(location) > limits.LocationMaxCodePoints):
			add("/defaultOfflineLocation", FieldTooLong)
		case location != "":
			out.DefaultOfflineLocation = &location
		}
	}
	if in.OwnerPhone != nil {
		phone := strings.TrimSpace(*in.OwnerPhone)
		switch {
		case !hasOnline:
			add("/ownerPhone", FieldNotAllowed)
		case phone == "":
			add("/ownerPhone", FieldRequired)
		case !e164Pattern.MatchString(phone):
			add("/ownerPhone", FieldInvalid)
		default:
			out.OwnerPhone = &phone
		}
	} else if hasOnline {
		add("/ownerPhone", FieldRequired)
	}

	if len(errs) > 0 {
		sorted := uniqueAndSortFieldErrors(errs)
		return CreateInvitationInput{}, &ValidationError{Fields: sorted}
	}
	return out, nil
}

func uniqueAndSortFieldErrors(fields []FieldError) []FieldError {
	sort.Slice(fields, func(i, j int) bool {
		if fields[i].Path != fields[j].Path {
			return fields[i].Path < fields[j].Path
		}
		return fields[i].Code < fields[j].Code
	})
	result := fields[:0]
	for _, field := range fields {
		if len(result) > 0 && result[len(result)-1] == field {
			continue
		}
		result = append(result, field)
	}
	return result
}

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func CloneString(value *string) *string {
	return cloneString(value)
}
