package memory

import (
	"sort"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/store"
)

// CreateMeeting checks the current Invitation and all Meetings before committing
// the complete snapshot under the same Store-wide lock.
func (s *Store) CreateMeeting(token string, input domain.MeetingCreateInput) (domain.Meeting, error) {
	input, err := domain.ValidateMeetingCreate(input, s.cfg.LocationMaxCodePoints)
	if err != nil {
		return domain.Meeting{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.clock.Now()
	invitation, err := s.activeInvitationByToken(token)
	if err != nil {
		return domain.Meeting{}, err
	}
	if input.ExpectedRevision != invitation.Revision {
		return domain.Meeting{}, domain.ErrInvitationStale
	}
	if err := domain.ValidateMeetingOffer(input, invitation); err != nil {
		return domain.Meeting{}, err
	}
	if !domain.IsAvailable(s.availabilityQuery(invitation, now), input.Start, input.DurationMinutes) {
		return domain.Meeting{}, domain.ErrSlotUnavailable
	}
	for attempt := 0; attempt < maxGenerationAttempts; attempt++ {
		id, err := s.newID()
		if err != nil {
			return domain.Meeting{}, store.ErrInternal
		}
		if _, exists := s.meetingsByID[id]; exists {
			continue
		}
		start := input.Start.In(s.location)
		meeting := domain.Meeting{
			ID: id, InvitationID: invitation.ID,
			Title: input.Title, WisherName: input.WisherName, Comment: input.Comment,
			TimeInterval:    domain.TimeInterval{Start: start, End: start.Add(time.Duration(input.DurationMinutes) * time.Minute)},
			DurationMinutes: input.DurationMinutes, Format: input.Format,
		}
		if input.Format == domain.FormatOffline {
			meeting.Location = *input.Location
		} else {
			meeting.OwnerPhone = *invitation.OwnerPhone
			meeting.WisherPhone = *input.WisherPhone
		}
		s.meetingsByID[id] = meeting
		return meeting, nil
	}
	return domain.Meeting{}, store.ErrInternal
}

// ListInvitationMeetings returns detached snapshots for an active or revoked Invitation.
func (s *Store) ListInvitationMeetings(invitationID string) ([]domain.Meeting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, exists := s.invitationsByID[invitationID]; !exists {
		return nil, domain.ErrInvitationNotFound
	}
	return s.sortedMeetings(func(meeting domain.Meeting) bool {
		return meeting.InvitationID == invitationID
	}), nil
}

// sortedMeetings requires the Store lock to be held.
func (s *Store) sortedMeetings(include func(domain.Meeting) bool) []domain.Meeting {
	meetings := make([]domain.Meeting, 0)
	for _, meeting := range s.meetingsByID {
		if include(meeting) {
			meetings = append(meetings, meeting)
		}
	}
	sort.Slice(meetings, func(i, j int) bool {
		if meetings[i].Start.Equal(meetings[j].Start) {
			return meetings[i].ID < meetings[j].ID
		}
		return meetings[i].Start.Before(meetings[j].Start)
	})
	return meetings
}
