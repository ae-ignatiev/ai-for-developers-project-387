// Package store defines the semantic booking storage contract used by HTTP.
package store

import (
	"errors"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
)

var ErrInternal = errors.New("internal error")

type Clock interface {
	Now() time.Time
}

type Generator func() (string, error)

type Store interface {
	CreateInvitation(input domain.CreateInvitationInput) (domain.Invitation, error)
	ListInvitations() ([]domain.Invitation, error)
	GetInvitation(id string) (domain.Invitation, error)
	UpdateInvitation(id string, input domain.UpdateInvitationInput) (domain.Invitation, error)
	RevokeInvitation(id string) (domain.Invitation, error)
	GetPublicInvitation(token string) (domain.PublicInvitation, error)
	GetPublicAvailability(token string, date string, durationMinutes int) (domain.PublicAvailability, error)
	CreateMeeting(token string, input domain.MeetingCreateInput) (domain.Meeting, error)
	ListInvitationMeetings(invitationID string) ([]domain.Meeting, error)
	GetDashboard() (domain.OwnerSchedule, error)
	GetCalendar(month string) (domain.OwnerSchedule, error)
	GetUpcomingMeetings(from, to string) (domain.OwnerSchedule, error)
}
