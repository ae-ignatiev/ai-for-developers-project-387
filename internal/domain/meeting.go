package domain

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrSlotUnavailable = errors.New("slot unavailable")

// Meeting is the immutable snapshot recorded when a Wisher books a time.
type Meeting struct {
	ID           string
	InvitationID string
	Title        string
	WisherName   string
	Comment      string
	TimeInterval
	DurationMinutes int
	Format          Format
	Location        string
	OwnerPhone      string
	WisherPhone     string
}

type MeetingCreateInput struct {
	ExpectedRevision int
	Start            time.Time
	DurationMinutes  int
	Title            string
	WisherName       string
	Comment          string
	Format           Format
	Location         *string
	WisherPhone      *string
}

// ValidateMeetingCreate checks fields independently of the current Invitation.
func ValidateMeetingCreate(input MeetingCreateInput, locationLimit int) (MeetingCreateInput, error) {
	var fields []FieldError
	add := func(path, code string) {
		fields = append(fields, FieldError{Path: path, Code: code})
	}
	text := func(path, raw string, limit int, required bool) string {
		value := strings.TrimSpace(raw)
		switch {
		case required && value == "":
			add(path, FieldRequired)
		case utf8.RuneCountInString(value) > limit:
			add(path, FieldTooLong)
		}
		return value
	}
	singleLine := func(path, value string) string {
		if strings.ContainsAny(value, "\r\n") {
			add(path, FieldInvalid)
		}
		return text(path, value, 100, true)
	}
	input.Title = singleLine("/title", input.Title)
	input.WisherName = singleLine("/wisherName", input.WisherName)
	input.Comment = text("/comment", input.Comment, 1000, false)
	if input.ExpectedRevision <= 0 {
		add("/expectedRevision", FieldOutOfRange)
	}
	if input.Start.IsZero() {
		add("/start", FieldRequired)
	}
	if input.DurationMinutes <= 0 {
		add("/durationMinutes", FieldOutOfRange)
	}
	switch input.Format {
	case FormatOffline:
		if input.Location == nil {
			add("/location", FieldRequired)
		} else {
			location := text("/location", *input.Location, locationLimit, true)
			input.Location = &location
		}
		if input.WisherPhone != nil {
			add("/wisherPhone", FieldNotAllowed)
		}
	case "":
		add("/format", FieldRequired)
	case FormatOnline:
		if input.Location != nil {
			add("/location", FieldNotAllowed)
		}
		if input.WisherPhone == nil {
			add("/wisherPhone", FieldRequired)
		} else {
			phone := strings.TrimSpace(*input.WisherPhone)
			switch {
			case phone == "":
				add("/wisherPhone", FieldRequired)
			case !e164Pattern.MatchString(phone):
				add("/wisherPhone", FieldInvalid)
			}
			input.WisherPhone = &phone
		}
	default:
		add("/format", FieldInvalid)
	}
	if len(fields) > 0 {
		return MeetingCreateInput{}, &ValidationError{Fields: uniqueAndSortFieldErrors(fields)}
	}
	return input, nil
}

// ValidateMeetingOffer checks a booking against its matching Invitation revision.
func ValidateMeetingOffer(input MeetingCreateInput, invitation Invitation) error {
	var fields []FieldError
	if !OffersDuration(invitation.DurationsMinutes, input.DurationMinutes) {
		fields = append(fields, FieldError{Path: "/durationMinutes", Code: FieldNotAllowed})
	}
	if !slices.Contains(invitation.Formats, input.Format) {
		fields = append(fields, FieldError{Path: "/format", Code: FieldNotAllowed})
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}
