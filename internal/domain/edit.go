package domain

import "errors"

// ErrInvitationStale reports that expectedRevision does not match the stored
// Invitation revision when replacing parameters.
var ErrInvitationStale = errors.New("invitation stale")

// UpdateInvitationInput fully replaces mutable Invitation parameters and
// carries the revision the Owner last saw.
type UpdateInvitationInput struct {
	ExpectedRevision int
	InvitationParameters
}

// ValidateUpdateInvitation trims, normalizes, and validates every replacement
// field plus the expected revision, returning all field errors in one pass.
func ValidateUpdateInvitation(in UpdateInvitationInput, limits ValidationLimits) (UpdateInvitationInput, error) {
	normalized, err := ValidateCreateInvitation(in.InvitationParameters, limits)
	var fields []FieldError
	if err != nil {
		var validation *ValidationError
		if !errors.As(err, &validation) {
			return UpdateInvitationInput{}, err
		}
		fields = append(fields, validation.Fields...)
	}
	if in.ExpectedRevision <= 0 {
		fields = append(fields, FieldError{Path: "/expectedRevision", Code: FieldOutOfRange})
	}
	if len(fields) > 0 {
		return UpdateInvitationInput{}, &ValidationError{Fields: uniqueAndSortFieldErrors(fields)}
	}
	return UpdateInvitationInput{
		ExpectedRevision:     in.ExpectedRevision,
		InvitationParameters: normalized,
	}, nil
}
