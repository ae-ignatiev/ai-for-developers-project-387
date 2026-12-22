package memory

import (
	"strings"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
)

func (s *Store) GetDashboard() (domain.OwnerSchedule, error) {
	return s.ownerSchedule(false, ""), nil
}

func (s *Store) GetCalendar(month string) (domain.OwnerSchedule, error) {
	return s.ownerSchedule(true, month), nil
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
