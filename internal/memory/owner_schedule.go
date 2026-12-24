package memory

import (
	"strings"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
)

func (s *Store) GetDashboard() (domain.OwnerSchedule, error) {
	return s.ownerSchedule(false, ""), nil
}

func (s *Store) GetCalendar(month string) (domain.OwnerSchedule, error) {
	return s.ownerSchedule(true, month), nil
}

// GetUpcomingMeetings returns Meetings whose Owner-local start date belongs to
// the intersection of the optional inclusive [from, to] range with the future
// part of the current booking window (tomorrow through its last day).
// from and to are already validated canonical YYYY-MM-DD dates or empty.
func (s *Store) GetUpcomingMeetings(from, to string) (domain.OwnerSchedule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	localNow := s.clock.Now().In(s.location)
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, time.UTC)
	first := today.AddDate(0, 0, 1).Format("2006-01-02")
	last := today.AddDate(0, 0, s.cfg.BookingWindowDays-1).Format("2006-01-02")
	if from == "" || from < first {
		from = first
	}
	if to == "" || to > last {
		to = last
	}
	currentDate := today.Format("2006-01-02")
	meetings := []domain.Meeting{}
	if from <= to {
		meetings = s.sortedMeetings(func(meeting domain.Meeting) bool {
			date := meeting.Start.In(s.location).Format("2006-01-02")
			return date >= from && date <= to
		})
		if limit := s.cfg.UpcomingMeetingsLimit; limit >= 0 && len(meetings) > limit {
			meetings = meetings[:limit]
		}
	}
	return domain.OwnerSchedule{
		OwnerTimeZone: s.cfg.OwnerTimeZone,
		CurrentDate:   currentDate,
		Meetings:      meetings,
	}, nil
}

func (s *Store) ownerSchedule(calendar bool, month string) domain.OwnerSchedule {
	s.mu.RLock()
	defer s.mu.RUnlock()

	today := s.clock.Now().In(s.location).Format("2006-01-02")
	if calendar && month == "" {
		month = today[:7]
	}
	datePrefix := today
	if calendar {
		datePrefix = month + "-"
	}
	return domain.OwnerSchedule{
		OwnerTimeZone: s.cfg.OwnerTimeZone,
		CurrentDate:   today,
		Month:         month,
		Meetings: s.sortedMeetings(func(meeting domain.Meeting) bool {
			return strings.HasPrefix(meeting.Start.In(s.location).Format("2006-01-02"), datePrefix)
		}),
	}
}
