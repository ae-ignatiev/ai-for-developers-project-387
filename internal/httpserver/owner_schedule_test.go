package httpserver_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/config"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
)

const (
	dashboardPath = "/api/owner/dashboard"
	calendarPath  = "/api/owner/calendar"
)

func TestOwnerScheduleUsesOwnerLocalStartDateAndSortsMeetings(t *testing.T) {
	t.Parallel()
	cfg := config.Defaults()
	cfg.WorkingHours = map[string][]config.Interval{
		"friday": {{Start: "00:00", End: "24:00"}},
		"monday": {{Start: "00:00", End: "24:00"}},
	}
	// January 1 in Moscow is still December 31 in UTC.
	clock := fixedClock{now: time.Date(2026, 12, 31, 21, 10, 0, 0, time.UTC)}
	handler := testHandler(memory.New(cfg, memory.WithClock(clock),
		memory.WithTokenGenerator((&sequenceGenerator{values: []string{"token-1"}}).Next)))
	response, body := request(t, handler, http.MethodPost, "/api/owner/invitations", validCreateBody(), "application/json")
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create Invitation = %d %s", response.StatusCode, body)
	}

	for _, booking := range []struct{ start, title, payload string }{
		{"2027-01-01T23:00:00+03:00", "Late", onlineMeetingBody},
		{"2027-01-01T00:30:00+03:00", "Early", meetingBody},
		{"2027-01-04T09:00:00+03:00", "Other day", meetingBody},
	} {
		input := strings.NewReplacer("2026-12-22T09:00:00+03:00", booking.start, " Тема ", booking.title).Replace(booking.payload)
		response, body = request(t, handler, http.MethodPost, meetingPath, input, "application/json")
		if response.StatusCode != http.StatusCreated {
			t.Fatalf("create Meeting = %d %s", response.StatusCode, body)
		}
	}

	for _, tt := range []struct {
		path, query, month string
		titles             []string
	}{
		{dashboardPath, "", "", []string{"Early", "Late"}},
		{calendarPath, "", "2027-01", []string{"Early", "Late", "Other day"}},
		{calendarPath, "?month=2026-12", "2026-12", []string{}},
		{calendarPath, "?month=2099-12", "2099-12", []string{}},
	} {
		t.Run(tt.path+tt.query, func(t *testing.T) {
			response, body := request(t, handler, http.MethodGet, tt.path+tt.query, "", "")
			if response.StatusCode != http.StatusOK {
				t.Fatalf("read = %d %s", response.StatusCode, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, http.MethodGet, tt.path, response.StatusCode, response.Header.Get("Content-Type"), body)
			var schedule struct {
				OwnerTimeZone string `json:"ownerTimeZone"`
				CurrentDate   string `json:"currentDate"`
				Month         string `json:"month"`
				Meetings      []struct {
					InvitationID string `json:"invitationId"`
					Title        string `json:"title"`
					Location     string `json:"location"`
					OwnerPhone   string `json:"ownerPhone"`
					WisherPhone  string `json:"wisherPhone"`
				} `json:"meetings"`
			}
			if err := json.Unmarshal(body, &schedule); err != nil {
				t.Fatal(err)
			}
			if schedule.OwnerTimeZone != "Europe/Moscow" || schedule.CurrentDate != "2027-01-01" || schedule.Month != tt.month || schedule.Meetings == nil {
				t.Fatalf("schedule metadata = %s", body)
			}
			titles := make([]string, 0, len(schedule.Meetings))
			for _, meeting := range schedule.Meetings {
				if meeting.InvitationID == "" {
					t.Fatalf("incomplete Meeting snapshot: %s", body)
				}
				if meeting.Title == "Late" {
					if meeting.Location != "" || meeting.OwnerPhone != "+79991234567" || meeting.WisherPhone != "+79990000001" {
						t.Fatalf("incorrect online snapshot: %s", body)
					}
				} else if meeting.Location != "Кафе" || meeting.OwnerPhone != "" || meeting.WisherPhone != "" {
					t.Fatalf("incorrect offline snapshot: %s", body)
				}
				titles = append(titles, meeting.Title)
			}
			if !slices.Equal(titles, tt.titles) {
				t.Fatalf("titles = %v, want %v", titles, tt.titles)
			}
		})
	}
}

func TestOwnerCalendarRejectsMalformedQueries(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))

	for _, query := range []string{
		"month=", "month=2026-2", "month=2026-00", "month=2026-13", "month=0000-01",
		"month=2026-12-01", "date=2026-12", "month=2026-12&month=2027-01",
		"month=2026-12&extra=1", "month=2026-12&ignored=%GG",
	} {
		t.Run(query, func(t *testing.T) {
			response, body := request(t, handler, http.MethodGet, calendarPath+"?"+query, "", "")
			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("read = %d %s", response.StatusCode, body)
			}
			assertJSONHeaders(t, response)
			assertErrorCode(t, body, "bad_request")
			assertOpenAPIResponse(t, http.MethodGet, calendarPath, response.StatusCode, response.Header.Get("Content-Type"), body)
		})
	}
}

func TestOwnerScheduleMethodsAndCanonicalPaths(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))
	for _, path := range []string{dashboardPath, calendarPath} {
		head, body := request(t, handler, http.MethodHead, path, "", "")
		if head.StatusCode != http.StatusOK || len(body) != 0 {
			t.Fatalf("HEAD %s = %d %s", path, head.StatusCode, body)
		}
		assertJSONHeaders(t, head)

		post, body := request(t, handler, http.MethodPost, path, "", "")
		if post.StatusCode != http.StatusMethodNotAllowed || post.Header.Get("Allow") != "GET, HEAD" {
			t.Fatalf("POST %s = %d %v %s", path, post.StatusCode, post.Header, body)
		}
		assertJSONHeaders(t, post)
		assertErrorCode(t, body, "method_not_allowed")

		missing, body := request(t, handler, http.MethodGet, path+"/", "", "")
		if missing.StatusCode != http.StatusNotFound {
			t.Fatalf("GET %s/ = %d %s", path, missing.StatusCode, body)
		}
		assertJSONHeaders(t, missing)
		assertErrorCode(t, body, "not_found")
	}
}
