package httpserver

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
)

type ownerScheduleResponse struct {
	OwnerTimeZone string                 `json:"ownerTimeZone"`
	CurrentDate   string                 `json:"currentDate"`
	Month         string                 `json:"month,omitempty"`
	Meetings      []ownerMeetingResponse `json:"meetings"`
}

type ownerMeetingResponse struct {
	meetingConfirmation
	InvitationID string `json:"invitationId"`
	Location     string `json:"location,omitempty"`
	OwnerPhone   string `json:"ownerPhone,omitempty"`
	WisherPhone  string `json:"wisherPhone,omitempty"`
}

type invitationHistoryResponse struct {
	Meetings []ownerMeetingResponse `json:"meetings"`
}

func (s *server) serveInvitationHistory(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeMethodNotAllowed(w, r, "GET, HEAD")
		return
	}
	meetings, err := s.store.ListInvitationMeetings(id)
	if errors.Is(err, domain.ErrInvitationNotFound) {
		writeAPIError(w, r, http.StatusNotFound, codeInvitationNotFound, "Invitation not found")
		return
	}
	if err != nil {
		writeInternalError(w, r)
		return
	}
	writeJSON(w, r, http.StatusOK, invitationHistoryResponse{Meetings: toOwnerMeetings(meetings)}, true)
}

func (s *server) serveDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeMethodNotAllowed(w, r, "GET, HEAD")
		return
	}
	schedule, err := s.store.GetDashboard()
	writeOwnerSchedule(w, r, schedule, err)
}

func (s *server) serveCalendar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeMethodNotAllowed(w, r, "GET, HEAD")
		return
	}
	month, ok := parseCalendarMonth(r.URL.RawQuery)
	if !ok {
		writeAPIError(w, r, http.StatusBadRequest, codeBadRequest, "Bad request")
		return
	}
	schedule, err := s.store.GetCalendar(month)
	writeOwnerSchedule(w, r, schedule, err)
}

func parseCalendarMonth(query string) (string, bool) {
	if query == "" {
		return "", true
	}
	values, err := url.ParseQuery(query)
	months := values["month"]
	if err != nil || len(values) != 1 || len(months) != 1 {
		return "", false
	}
	month := months[0]
	parsed, err := time.Parse("2006-01", month)
	return month, err == nil && parsed.Year() > 0 && parsed.Format("2006-01") == month
}

func writeOwnerSchedule(w http.ResponseWriter, r *http.Request, schedule domain.OwnerSchedule, err error) {
	if err != nil {
		writeInternalError(w, r)
		return
	}
	writeJSON(w, r, http.StatusOK, ownerScheduleResponse{
		OwnerTimeZone: schedule.OwnerTimeZone, CurrentDate: schedule.CurrentDate,
		Month: schedule.Month, Meetings: toOwnerMeetings(schedule.Meetings),
	}, true)
}

func toOwnerMeetings(source []domain.Meeting) []ownerMeetingResponse {
	meetings := make([]ownerMeetingResponse, 0, len(source))
	for _, meeting := range source {
		meetings = append(meetings, ownerMeetingResponse{
			meetingConfirmation: newMeetingConfirmation(meeting),
			InvitationID:        meeting.InvitationID,
			Location:            meeting.Location,
			OwnerPhone:          meeting.OwnerPhone,
			WisherPhone:         meeting.WisherPhone,
		})
	}
	return meetings
}
