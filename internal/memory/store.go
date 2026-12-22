// Package memory implements the in-process semantic Store for M0.
package memory

import (
	"crypto/rand"
	"encoding/base64"
	"sort"
	"sync"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/config"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/store"
)

const (
	maxGenerationAttempts = 8
	idBytes               = 16
	tokenBytes            = 32
)

type Store struct {
	mu                  sync.RWMutex
	cfg                 config.Config
	location            *time.Location
	rules               domain.AvailabilityRules
	clock               store.Clock
	newID               store.Generator
	newToken            store.Generator
	invitationsByID     map[string]domain.Invitation
	invitationIDByToken map[string]string
	meetingsByID        map[string]domain.Meeting
}

type options struct {
	clock    store.Clock
	newID    store.Generator
	newToken store.Generator
}

type Option func(*options)

func WithClock(clock store.Clock) Option {
	return func(o *options) {
		if clock != nil {
			o.clock = clock
		}
	}
}

func WithIDGenerator(generator store.Generator) Option {
	return func(o *options) {
		if generator != nil {
			o.newID = generator
		}
	}
}

func WithTokenGenerator(generator store.Generator) Option {
	return func(o *options) {
		if generator != nil {
			o.newToken = generator
		}
	}
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// New creates an empty Store. Separate instances share no state.
func New(cfg config.Config, opts ...Option) *Store {
	o := options{
		clock:    systemClock{},
		newID:    func() (string, error) { return randomBase64(idBytes) },
		newToken: func() (string, error) { return randomBase64(tokenBytes) },
	}
	for _, opt := range opts {
		opt(&o)
	}
	location, err := time.LoadLocation(cfg.OwnerTimeZone)
	if err != nil {
		location = time.UTC
	}
	return &Store{
		cfg:                 cloneConfig(cfg),
		location:            location,
		rules:               buildAvailabilityRules(cfg, location),
		clock:               o.clock,
		newID:               o.newID,
		newToken:            o.newToken,
		invitationsByID:     make(map[string]domain.Invitation),
		invitationIDByToken: make(map[string]string),
		meetingsByID:        make(map[string]domain.Meeting),
	}
}

func randomBase64(size int) (string, error) {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return "", store.ErrInternal
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func (s *Store) CreateInvitation(input domain.CreateInvitationInput) (domain.Invitation, error) {
	normalized, err := domain.ValidateCreateInvitation(input, domain.ValidationLimits{
		StartGridMinutes:      s.cfg.StartGridMinutes,
		LocationMaxCodePoints: s.cfg.LocationMaxCodePoints,
	})
	if err != nil {
		return domain.Invitation{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for attempt := 0; attempt < maxGenerationAttempts; attempt++ {
		id, err := s.newID()
		if err != nil {
			return domain.Invitation{}, store.ErrInternal
		}
		token, err := s.newToken()
		if err != nil {
			return domain.Invitation{}, store.ErrInternal
		}
		_, idExists := s.invitationsByID[id]
		_, tokenExists := s.invitationIDByToken[token]
		if idExists || tokenExists {
			continue
		}
		now := s.clock.Now().UTC()
		invitation := domain.Invitation{
			ID:                     id,
			Token:                  token,
			Status:                 domain.StatusActive,
			Revision:               1,
			Name:                   normalized.Name,
			Description:            domain.CloneString(normalized.Description),
			DurationsMinutes:       append([]int(nil), normalized.DurationsMinutes...),
			Formats:                append([]domain.Format(nil), normalized.Formats...),
			DefaultOfflineLocation: domain.CloneString(normalized.DefaultOfflineLocation),
			OwnerPhone:             domain.CloneString(normalized.OwnerPhone),
			CreatedAt:              now,
			UpdatedAt:              now,
		}
		s.invitationsByID[id] = invitation
		s.invitationIDByToken[token] = id
		return invitation.Clone(), nil
	}
	return domain.Invitation{}, store.ErrInternal
}

func (s *Store) ListInvitations() ([]domain.Invitation, error) {
	s.mu.RLock()
	list := make([]domain.Invitation, 0, len(s.invitationsByID))
	for _, invitation := range s.invitationsByID {
		list = append(list, invitation.Clone())
	}
	s.mu.RUnlock()
	sort.Slice(list, func(i, j int) bool {
		if !list[i].CreatedAt.Equal(list[j].CreatedAt) {
			return list[i].CreatedAt.After(list[j].CreatedAt)
		}
		return list[i].ID < list[j].ID
	})
	return list, nil
}

func (s *Store) GetInvitation(id string) (domain.Invitation, error) {
	s.mu.RLock()
	invitation, ok := s.invitationsByID[id]
	s.mu.RUnlock()
	if !ok {
		return domain.Invitation{}, domain.ErrInvitationNotFound
	}
	return invitation.Clone(), nil
}

// UpdateInvitation fully replaces the mutable parameters of an Invitation when
// expectedRevision matches the stored revision, then increments the revision.
func (s *Store) UpdateInvitation(id string, input domain.UpdateInvitationInput) (domain.Invitation, error) {
	normalized, err := domain.ValidateUpdateInvitation(input, domain.ValidationLimits{
		StartGridMinutes:      s.cfg.StartGridMinutes,
		LocationMaxCodePoints: s.cfg.LocationMaxCodePoints,
	})
	if err != nil {
		return domain.Invitation{}, err
	}
	s.mu.Lock()
	invitation, ok := s.invitationsByID[id]
	if !ok {
		s.mu.Unlock()
		return domain.Invitation{}, domain.ErrInvitationNotFound
	}
	if invitation.Status == domain.StatusRevoked {
		s.mu.Unlock()
		return domain.Invitation{}, domain.ErrInvitationRevoked
	}
	if invitation.Revision != normalized.ExpectedRevision {
		s.mu.Unlock()
		return domain.Invitation{}, domain.ErrInvitationStale
	}
	now := s.clock.Now().UTC()
	invitation.Name = normalized.Name
	invitation.Description = domain.CloneString(normalized.Description)
	invitation.DurationsMinutes = append([]int(nil), normalized.DurationsMinutes...)
	invitation.Formats = append([]domain.Format(nil), normalized.Formats...)
	invitation.DefaultOfflineLocation = domain.CloneString(normalized.DefaultOfflineLocation)
	invitation.OwnerPhone = domain.CloneString(normalized.OwnerPhone)
	invitation.Revision++
	invitation.UpdatedAt = now
	s.invitationsByID[id] = invitation
	s.mu.Unlock()
	return invitation.Clone(), nil
}

func (s *Store) RevokeInvitation(id string) (domain.Invitation, error) {
	s.mu.Lock()
	invitation, ok := s.invitationsByID[id]
	if !ok {
		s.mu.Unlock()
		return domain.Invitation{}, domain.ErrInvitationNotFound
	}
	if invitation.Status == domain.StatusRevoked {
		s.mu.Unlock()
		return invitation.Clone(), nil
	}
	now := s.clock.Now().UTC()
	revokedAt := now
	invitation.Status = domain.StatusRevoked
	invitation.Revision++
	invitation.UpdatedAt = now
	invitation.RevokedAt = &revokedAt
	s.invitationsByID[id] = invitation
	s.mu.Unlock()
	return invitation.Clone(), nil
}

func (s *Store) GetPublicInvitation(token string) (domain.PublicInvitation, error) {
	s.mu.RLock()
	invitation, err := s.activeInvitationByToken(token)
	if err != nil {
		s.mu.RUnlock()
		return domain.PublicInvitation{}, err
	}
	now := s.clock.Now().In(s.location)
	s.mu.RUnlock()

	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.location)
	end := start.AddDate(0, 0, s.cfg.BookingWindowDays-1)
	return domain.PublicInvitation{
		Revision:               invitation.Revision,
		Description:            domain.CloneString(invitation.Description),
		DurationsMinutes:       append([]int(nil), invitation.DurationsMinutes...),
		Formats:                append([]domain.Format(nil), invitation.Formats...),
		DefaultOfflineLocation: domain.CloneString(invitation.DefaultOfflineLocation),
		OwnerPhone:             domain.CloneString(invitation.OwnerPhone),
		OwnerTimeZone:          s.cfg.OwnerTimeZone,
		BookingWindow: domain.BookingWindow{
			StartDate: start.Format("2006-01-02"),
			EndDate:   end.Format("2006-01-02"),
		},
		StartGridMinutes: s.cfg.StartGridMinutes,
	}, nil
}

// GetPublicAvailability returns the free public starts for one Owner-local date
// and offered duration of an active Invitation. Exactly one clock read happens
// per call, after the store lock is acquired. Unknown and revoked tokens keep
// their public lookup errors; an unoffered duration fails /durationMinutes.
func (s *Store) GetPublicAvailability(token string, date string, durationMinutes int) (domain.PublicAvailability, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	invitation, err := s.activeInvitationByToken(token)
	if err != nil {
		return domain.PublicAvailability{}, err
	}
	starts, err := domain.AvailableStarts(s.availabilityQuery(invitation, s.clock.Now()), date, durationMinutes)
	if err != nil {
		return domain.PublicAvailability{}, err
	}
	return domain.PublicAvailability{
		Revision:        invitation.Revision,
		Date:            date,
		DurationMinutes: durationMinutes,
		Starts:          starts,
	}, nil
}

// activeInvitationByToken requires the Store lock to be held.
func (s *Store) activeInvitationByToken(token string) (domain.Invitation, error) {
	id, ok := s.invitationIDByToken[token]
	if !ok {
		return domain.Invitation{}, domain.ErrInvitationNotFound
	}
	invitation := s.invitationsByID[id]
	if invitation.Status == domain.StatusRevoked {
		return domain.Invitation{}, domain.ErrInvitationRevoked
	}
	return invitation, nil
}

// availabilityQuery takes a consistent view of all busy intervals under the Store lock.
func (s *Store) availabilityQuery(invitation domain.Invitation, now time.Time) domain.AvailabilityQuery {
	busy := make([]domain.TimeInterval, 0, len(s.meetingsByID))
	for _, meeting := range s.meetingsByID {
		busy = append(busy, meeting.TimeInterval)
	}
	return domain.AvailabilityQuery{Rules: s.rules, Now: now, OfferedDurations: invitation.DurationsMinutes, Busy: busy}
}

// buildAvailabilityRules projects the immutable Owner config onto the single
// availability predicate. Invalid wall-clock values are skipped here because
// config.Load already validates every input path.
func buildAvailabilityRules(cfg config.Config, location *time.Location) domain.AvailabilityRules {
	rules := domain.AvailabilityRules{
		Location:          location,
		BookingWindowDays: cfg.BookingWindowDays,
		StartGridMinutes:  cfg.StartGridMinutes,
		StopSlots:         make([]domain.StopSlot, 0, len(cfg.StopSlots)),
	}
	for name, intervals := range cfg.WorkingHours {
		weekday, ok := config.Weekday(name)
		if !ok {
			continue
		}
		for _, interval := range intervals {
			if bounds, ok := configInterval(interval); ok {
				rules.WorkingHours[weekday] = append(rules.WorkingHours[weekday], bounds)
			}
		}
	}
	for _, stop := range cfg.StopSlots {
		if bounds, ok := configInterval(stop.Interval); ok {
			rules.StopSlots = append(rules.StopSlots, domain.StopSlot{Date: stop.Date, MinuteInterval: bounds})
		}
	}
	return rules
}

func configInterval(interval config.Interval) (domain.MinuteInterval, bool) {
	start, okStart := config.Minutes(interval.Start)
	end, okEnd := config.Minutes(interval.End)
	if !okStart || !okEnd || start < 0 || start >= end || end > 1440 {
		return domain.MinuteInterval{}, false
	}
	return domain.MinuteInterval{Start: start, End: end}, true
}

func cloneConfig(cfg config.Config) config.Config {
	clone := cfg
	clone.WorkingHours = make(map[string][]config.Interval, len(cfg.WorkingHours))
	for day, intervals := range cfg.WorkingHours {
		clone.WorkingHours[day] = append([]config.Interval(nil), intervals...)
	}
	clone.StopSlots = append([]config.StopSlot(nil), cfg.StopSlots...)
	return clone
}
