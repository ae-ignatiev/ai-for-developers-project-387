package httpserver_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/config"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/store"
)

const upcomingPath = "/api/owner/upcoming-meetings"

type upcomingFixture struct {
	handler      http.Handler
	storage      *memory.Store
	invitationID string
	location     *time.Location
}

type upcomingMeetingJSON struct {
	ID              string `json:"id"`
	InvitationID    string `json:"invitationId"`
	Title           string `json:"title"`
	Start           string `json:"start"`
	End             string `json:"end"`
	DurationMinutes int    `json:"durationMinutes"`
	Format          string `json:"format"`
	WisherName      string `json:"wisherName"`
	Location        string `json:"location"`
	OwnerPhone      string `json:"ownerPhone"`
	WisherPhone     string `json:"wisherPhone"`
	Comment         string `json:"comment"`
}

type upcomingResponseJSON struct {
	OwnerTimeZone string                `json:"ownerTimeZone"`
	CurrentDate   string                `json:"currentDate"`
	Meetings      []upcomingMeetingJSON `json:"meetings"`
}

func upcomingConfig(limit int) config.Config {
	cfg := config.Defaults()
	cfg.UpcomingMeetingsLimit = limit
	cfg.WorkingHours = make(map[string][]config.Interval)
	for _, day := range []string{
		"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday",
	} {
		cfg.WorkingHours[day] = []config.Interval{{Start: "00:00", End: "24:00"}}
	}
	return cfg
}

func newUpcomingFixture(t *testing.T, cfg config.Config, clock store.Clock, options ...memory.Option) upcomingFixture {
	t.Helper()
	location, err := time.LoadLocation(cfg.OwnerTimeZone)
	if err != nil {
		t.Fatal(err)
	}
	storeOptions := []memory.Option{
		memory.WithClock(clock),
		memory.WithTokenGenerator((&sequenceGenerator{values: []string{"token-1"}}).Next),
	}
	storage := memory.New(cfg, append(storeOptions, options...)...)
	handler := testHandler(storage)
	response, body := request(t, handler, http.MethodPost, "/api/owner/invitations",
		`{"name":"Предстоящие","durationsMinutes":[15],"formats":["offline"],"defaultOfflineLocation":"Офис"}`,
		"application/json")
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create Invitation = %d %s", response.StatusCode, body)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &created); err != nil || created.ID == "" {
		t.Fatalf("decode created Invitation %s: %v", body, err)
	}
	return upcomingFixture{
		handler: handler, storage: storage, invitationID: created.ID, location: location,
	}
}

func (f upcomingFixture) seed(t *testing.T, start time.Time, title string) {
	t.Helper()
	location := "Офис"
	if _, err := f.storage.CreateMeeting("token-1", domain.MeetingCreateInput{
		ExpectedRevision: 1,
		Start:            start,
		DurationMinutes:  15,
		Title:            title,
		WisherName:       "Анна",
		Format:           domain.FormatOffline,
		Location:         &location,
	}); err != nil {
		t.Fatalf("seed Meeting %q at %s: %v", title, start, err)
	}
}

func decodeUpcomingOK(t *testing.T, handler http.Handler, query string) (upcomingResponseJSON, *http.Response, []byte) {
	t.Helper()
	response, body := request(t, handler, http.MethodGet, upcomingPath+query, "", "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d %s", query, response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodGet, upcomingPath, response.StatusCode, response.Header.Get("Content-Type"), body)
	var result upcomingResponseJSON
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	if result.Meetings == nil {
		t.Fatalf("meetings = null, want an array: %s", body)
	}
	return result, response, body
}

func titles(meetings []upcomingMeetingJSON) []string {
	result := make([]string, len(meetings))
	for index, meeting := range meetings {
		result[index] = meeting.Title
	}
	return result
}

func TestUpcomingMeetingsDefaultWindowAndRevokedInvitation(t *testing.T) {
	t.Parallel()
	clock := fixedClock{now: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}
	fixture := newUpcomingFixture(t, upcomingConfig(30), clock)
	loc := fixture.location
	fixture.seed(t, time.Date(2026, 12, 19, 15, 0, 0, 0, loc), "Сегодня")
	fixture.seed(t, time.Date(2026, 12, 20, 9, 0, 0, 0, loc), "Завтра")
	fixture.seed(t, time.Date(2026, 12, 25, 10, 0, 0, 0, loc), "Двадцать пятое")
	fixture.seed(t, time.Date(2026, 12, 25, 12, 0, 0, 0, loc), "Двадцать пятое позже")
	fixture.seed(t, time.Date(2027, 1, 1, 9, 0, 0, 0, loc), "Последний день окна")
	if _, err := fixture.storage.RevokeInvitation(fixture.invitationID); err != nil {
		t.Fatal(err)
	}

	result, _, body := decodeUpcomingOK(t, fixture.handler, "")
	if result.OwnerTimeZone != "Europe/Moscow" || result.CurrentDate != "2026-12-19" {
		t.Fatalf("metadata = %+v: %s", result, body)
	}
	want := []string{"Завтра", "Двадцать пятое", "Двадцать пятое позже", "Последний день окна"}
	if got := titles(result.Meetings); !slices.Equal(got, want) {
		t.Fatalf("titles = %v, want %v", got, want)
	}
	for _, meeting := range result.Meetings {
		if meeting.InvitationID != fixture.invitationID || meeting.Location != "Офис" ||
			meeting.DurationMinutes != 15 || meeting.Format != "offline" || meeting.WisherName != "Анна" {
			t.Fatalf("incomplete Meeting snapshot: %+v", meeting)
		}
	}
	if strings.Contains(string(body), `"title":"Сегодня"`) {
		t.Fatalf("today's Meeting leaked into upcoming list: %s", body)
	}
}

func TestUpcomingMeetingsSortByStart(t *testing.T) {
	t.Parallel()
	clock := fixedClock{now: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}
	fixture := newUpcomingFixture(t, upcomingConfig(30), clock,
		memory.WithIDGenerator((&sequenceGenerator{
			values: []string{"invitation", "meeting-d", "meeting-c", "meeting-b", "meeting-a"},
		}).Next),
	)
	loc := fixture.location
	start := time.Date(2026, 12, 20, 9, 0, 0, 0, loc)
	fixture.seed(t, start.Add(30*time.Minute), "Третья по времени")
	fixture.seed(t, start.Add(60*time.Minute), "Четвёртая по времени")
	fixture.seed(t, start, "Первая по времени")
	fixture.seed(t, start.Add(15*time.Minute), "Вторая по времени")

	result, _, body := decodeUpcomingOK(t, fixture.handler, "")
	want := []string{"Первая по времени", "Вторая по времени", "Третья по времени", "Четвёртая по времени"}
	if got := titles(result.Meetings); !slices.Equal(got, want) {
		t.Fatalf("titles = %v, want %v: %s", got, want, body)
	}
}

func TestUpcomingMeetingsOneDayWindowIsEmpty(t *testing.T) {
	t.Parallel()
	cfg := upcomingConfig(30)
	cfg.BookingWindowDays = 1
	clock := fixedClock{now: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}
	fixture := newUpcomingFixture(t, cfg, clock)
	fixture.seed(t, time.Date(2026, 12, 19, 15, 0, 0, 0, fixture.location), "Сегодня")

	result, _, body := decodeUpcomingOK(t, fixture.handler, "")
	if result.CurrentDate != "2026-12-19" || len(result.Meetings) != 0 {
		t.Fatalf("one-day window result = %+v: %s", result, body)
	}
	if !strings.Contains(string(body), `"meetings":[]`) {
		t.Fatalf("empty result body = %s, want meetings:[]", body)
	}
}

func TestUpcomingMeetingsUseOwnerLocalDatesAndTimeZone(t *testing.T) {
	t.Parallel()
	cfg := upcomingConfig(30)
	cfg.OwnerTimeZone = "America/New_York"
	// 2026-12-30 22:30 in New York, already 2026-12-31 in UTC.
	clock := fixedClock{now: time.Date(2026, 12, 31, 3, 30, 0, 0, time.UTC)}
	fixture := newUpcomingFixture(t, cfg, clock)
	loc := fixture.location
	fixture.seed(t, time.Date(2026, 12, 31, 4, 30, 0, 0, time.UTC), "Сегодня по Владельцу")
	fixture.seed(t, time.Date(2026, 12, 31, 5, 30, 0, 0, time.UTC), "Начало завтрашнего дня")
	fixture.seed(t, time.Date(2027, 1, 1, 4, 30, 0, 0, time.UTC), "Конец завтрашнего дня")
	fixture.seed(t, time.Date(2027, 1, 12, 22, 0, 0, 0, loc), "Последний день")

	result, _, body := decodeUpcomingOK(t, fixture.handler, "")
	if result.OwnerTimeZone != "America/New_York" || result.CurrentDate != "2026-12-30" {
		t.Fatalf("metadata = %+v: %s", result, body)
	}
	want := []string{"Начало завтрашнего дня", "Конец завтрашнего дня", "Последний день"}
	if got := titles(result.Meetings); !slices.Equal(got, want) {
		t.Fatalf("default titles = %v, want %v", got, want)
	}
	if result.Meetings[0].Start != "2026-12-31T05:30:00Z" && !strings.HasPrefix(result.Meetings[0].Start, "2026-12-31T00:30:00-05:00") {
		t.Fatalf("unexpected owner-local start serialization: %s", result.Meetings[0].Start)
	}
	if result.Meetings[2].Start != "2027-01-12T22:00:00-05:00" {
		t.Fatalf("last day start = %s, want owner offset", result.Meetings[2].Start)
	}

	scoped, _, _ := decodeUpcomingOK(t, fixture.handler, "?from=2026-12-31&to=2026-12-31")
	if got := titles(scoped.Meetings); !slices.Equal(got, want[:2]) {
		t.Fatalf("owner-local Dec 31 titles = %v, want %v", got, want[:2])
	}
}

func TestUpcomingMeetingsApplyGlobalLimitAfterSorting(t *testing.T) {
	t.Parallel()
	clock := fixedClock{now: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}

	t.Run("default 30", func(t *testing.T) {
		t.Parallel()
		fixture := newUpcomingFixture(t, upcomingConfig(30), clock)
		base := time.Date(2026, 12, 20, 9, 0, 0, 0, fixture.location)
		want := make([]string, 0, 30)
		for index := 0; index < 32; index++ {
			title := fmt.Sprintf("Встреча %02d", index+1)
			fixture.seed(t, base.Add(time.Duration(index)*15*time.Minute), title)
			if index < 30 {
				want = append(want, title)
			}
		}
		result, _, _ := decodeUpcomingOK(t, fixture.handler, "")
		if got := titles(result.Meetings); !slices.Equal(got, want) {
			t.Fatalf("default limit titles = %v, want %v", got, want)
		}
	})

	t.Run("configured limit spans days", func(t *testing.T) {
		t.Parallel()
		fixture := newUpcomingFixture(t, upcomingConfig(3), clock)
		fixture.seed(t, time.Date(2026, 12, 20, 9, 0, 0, 0, fixture.location), "Первый")
		fixture.seed(t, time.Date(2026, 12, 20, 10, 0, 0, 0, fixture.location), "Второй")
		fixture.seed(t, time.Date(2026, 12, 21, 9, 0, 0, 0, fixture.location), "Третий")
		fixture.seed(t, time.Date(2026, 12, 21, 10, 0, 0, 0, fixture.location), "Четвёртый")
		result, _, _ := decodeUpcomingOK(t, fixture.handler, "")
		want := []string{"Первый", "Второй", "Третий"}
		if got := titles(result.Meetings); !slices.Equal(got, want) {
			t.Fatalf("configured limit titles = %v, want %v", got, want)
		}
	})
}

func TestUpcomingMeetingsDateRangeQuery(t *testing.T) {
	t.Parallel()
	clock := fixedClock{now: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}
	fixture := newUpcomingFixture(t, upcomingConfig(30), clock)
	fixture.seed(t, time.Date(2026, 12, 19, 15, 0, 0, 0, fixture.location), "Сегодня")
	fixture.seed(t, time.Date(2026, 12, 20, 9, 0, 0, 0, fixture.location), "Завтра")
	fixture.seed(t, time.Date(2026, 12, 25, 10, 0, 0, 0, fixture.location), "Двадцать пятое")
	fixture.seed(t, time.Date(2027, 1, 1, 9, 0, 0, 0, fixture.location), "Последний день")

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"default", "", []string{"Завтра", "Двадцать пятое", "Последний день"}},
		{"inclusive subrange", "?from=2026-12-24&to=2026-12-31", []string{"Двадцать пятое"}},
		{"only from", "?from=2026-12-26", []string{"Последний день"}},
		{"only to", "?to=2026-12-24", []string{"Завтра"}},
		{"single day", "?from=2026-12-20&to=2026-12-20", []string{"Завтра"}},
		{"outside future window", "?from=2027-02-01", []string{}},
		{"before tomorrow", "?to=2026-12-01", []string{}},
		{"clamped both sides", "?from=2026-12-01&to=2027-02-01", []string{"Завтра", "Двадцать пятое", "Последний день"}},
		{"clamped from", "?from=2026-12-25&to=2027-02-01", []string{"Двадцать пятое", "Последний день"}},
		{"entirely after", "?from=2027-02-01&to=2027-02-02", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result, _, body := decodeUpcomingOK(t, fixture.handler, tt.query)
			if got := titles(result.Meetings); !slices.Equal(got, tt.want) {
				t.Fatalf("titles = %v, want %v: %s", got, tt.want, body)
			}
		})
	}
}

func TestUpcomingMeetingsQueryErrorsAndMethods(t *testing.T) {
	t.Parallel()
	clock := fixedClock{now: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}
	fixture := newUpcomingFixture(t, upcomingConfig(30), clock)

	for _, query := range []string{
		"?from=", "?to=", "?from=2026-12-5", "?to=2026-12-5",
		"?from=0000-01-01", "?to=0000-01-01",
		"?from=2026-13-01", "?to=2026-02-29", "?from=2026-12-25T00:00:00Z",
		"?from=2026-12-25&from=2026-12-26", "?to=2026-12-25&to=2026-12-26",
		"?extra=1", "?from=2026-12-25&extra=1", "?from=2026-12-25&to=2026-12-26&extra=1",
		"?from=%ZZ", "?from=2026-12-25;to=2026-12-26",
	} {
		t.Run("invalid "+query, func(t *testing.T) {
			t.Parallel()
			response, body := request(t, fixture.handler, http.MethodGet, upcomingPath+query, "", "")
			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", response.StatusCode, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, http.MethodGet, upcomingPath, response.StatusCode, response.Header.Get("Content-Type"), body)
			assertErrorCode(t, body, "bad_request")
		})
	}

	for _, query := range []string{
		"?from=2026-12-31&to=2026-12-25",
		"?from=2027-02-01&to=2026-12-01",
	} {
		t.Run("inverted "+query, func(t *testing.T) {
			t.Parallel()
			response, body := request(t, fixture.handler, http.MethodGet, upcomingPath+query, "", "")
			if response.StatusCode != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422: %s", response.StatusCode, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, http.MethodGet, upcomingPath, response.StatusCode, response.Header.Get("Content-Type"), body)
			assertErrorCode(t, body, "validation_failed")
			var envelope struct {
				Error struct {
					FieldErrors []struct {
						Path string `json:"path"`
						Code string `json:"code"`
					} `json:"fieldErrors"`
				} `json:"error"`
			}
			if err := json.Unmarshal(body, &envelope); err != nil {
				t.Fatal(err)
			}
			if len(envelope.Error.FieldErrors) != 1 || envelope.Error.FieldErrors[0].Path != "/to" ||
				envelope.Error.FieldErrors[0].Code != "out_of_range" {
				t.Fatalf("fieldErrors = %+v", envelope.Error.FieldErrors)
			}
		})
	}

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		t.Run("method "+method, func(t *testing.T) {
			t.Parallel()
			response, body := request(t, fixture.handler, method, upcomingPath, "", "")
			if response.StatusCode != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, want 405: %s", response.StatusCode, body)
			}
			if allow := response.Header.Get("Allow"); allow != "GET, HEAD" {
				t.Fatalf("Allow = %q, want GET, HEAD", allow)
			}
			assertJSONHeaders(t, response)
			assertErrorCode(t, body, "method_not_allowed")
		})
	}

	head, headBody := request(t, fixture.handler, http.MethodHead, upcomingPath+"?from=2026-12-20", "", "")
	if head.StatusCode != http.StatusOK || len(headBody) != 0 {
		t.Fatalf("HEAD = %d %q, want 200 with empty body", head.StatusCode, headBody)
	}
	assertJSONHeaders(t, head)
	get, getBody := request(t, fixture.handler, http.MethodGet, upcomingPath+"?from=2026-12-20", "", "")
	if get.StatusCode != http.StatusOK {
		t.Fatalf("GET = %d %s", get.StatusCode, getBody)
	}
	for _, header := range []string{"Content-Type", "Cache-Control"} {
		if head.Header.Get(header) != get.Header.Get(header) {
			t.Errorf("HEAD/GET %s = %q/%q", header, head.Header.Get(header), get.Header.Get(header))
		}
	}
}
