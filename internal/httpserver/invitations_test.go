package httpserver_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/config"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/httpserver"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/store"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type sequenceGenerator struct {
	values []string
	err    error
}

func (g *sequenceGenerator) Next() (string, error) {
	if g.err != nil {
		return "", g.err
	}
	if len(g.values) == 0 {
		return "", errors.New("exhausted")
	}
	value := g.values[0]
	if len(g.values) > 1 {
		g.values = g.values[1:]
	}
	return value, nil
}

func testStore(t *testing.T, opts ...memory.Option) *memory.Store {
	t.Helper()
	base := []memory.Option{memory.WithClock(fixedClock{now: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)})}
	return memory.New(config.Defaults(), append(base, opts...)...)
}

func testHandler(storage store.Store) http.Handler {
	return httpserver.New(fstest.MapFS{"index.html": {Data: []byte("<html>Регистратура</html>")}}, storage)
}

func request(t *testing.T, handler http.Handler, method, path, body, contentType string) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	response := recorder.Result()
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response, data
}

func validCreateBody(extra ...string) string {
	fields := []string{
		`"name":"  Подбор времени  "`,
		`"description":"  Описание  "`,
		`"durationsMinutes":[60,30]`,
		`"formats":["online","offline"]`,
		`"defaultOfflineLocation":"  Офис  "`,
		`"ownerPhone":"  +79991234567  "`,
	}
	fields = append(fields, extra...)
	return "{" + strings.Join(fields, ",") + "}"
}

func assertJSONHeaders(t *testing.T, response *http.Response) {
	t.Helper()
	if got := response.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got := response.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

func TestCreateInvitationHTTP(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))
	response, body := request(t, handler, http.MethodPost, "/api/owner/invitations", validCreateBody(), "application/json; charset=utf-8")
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	if location := response.Header.Get("Location"); location != "" {
		t.Fatalf("unexpected Location header %q", location)
	}
	assertOpenAPIResponse(t, http.MethodPost, "/api/owner/invitations", response.StatusCode, response.Header.Get("Content-Type"), body)

	var invitation struct {
		ID                     string   `json:"id"`
		Status                 string   `json:"status"`
		Revision               int      `json:"revision"`
		PublicPath             string   `json:"publicPath"`
		Name                   string   `json:"name"`
		Description            string   `json:"description"`
		DurationsMinutes       []int    `json:"durationsMinutes"`
		Formats                []string `json:"formats"`
		DefaultOfflineLocation string   `json:"defaultOfflineLocation"`
		OwnerPhone             string   `json:"ownerPhone"`
		CreatedAt              string   `json:"createdAt"`
		UpdatedAt              string   `json:"updatedAt"`
	}
	if err := json.Unmarshal(body, &invitation); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_-]{22}$`).MatchString(invitation.ID) {
		t.Errorf("id = %q", invitation.ID)
	}
	if invitation.Status != "active" || invitation.Revision != 1 {
		t.Errorf("status/revision = %q/%d", invitation.Status, invitation.Revision)
	}
	if invitation.Name != "Подбор времени" || invitation.Description != "Описание" || invitation.DefaultOfflineLocation != "Офис" || invitation.OwnerPhone != "+79991234567" {
		t.Errorf("trimmed fields = %+v", invitation)
	}
	if !reflect.DeepEqual(invitation.DurationsMinutes, []int{30, 60}) || !reflect.DeepEqual(invitation.Formats, []string{"offline", "online"}) {
		t.Errorf("normalized collections = %+v", invitation)
	}
	if !strings.HasPrefix(invitation.PublicPath, "/i/") || !regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`).MatchString(strings.TrimPrefix(invitation.PublicPath, "/i/")) {
		t.Errorf("publicPath = %q", invitation.PublicPath)
	}
	createdAt, err := time.Parse(time.RFC3339, invitation.CreatedAt)
	if err != nil {
		t.Fatal(err)
	}
	updatedAt, err := time.Parse(time.RFC3339, invitation.UpdatedAt)
	if err != nil {
		t.Fatal(err)
	}
	if createdAt.Location() != time.UTC || !createdAt.Equal(updatedAt) || !createdAt.Equal(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("timestamps = %s / %s", invitation.CreatedAt, invitation.UpdatedAt)
	}

	detailResponse, detailBody := request(t, handler, http.MethodGet, "/api/owner/invitations/"+invitation.ID, "", "")
	if detailResponse.StatusCode != http.StatusOK {
		t.Fatalf("detail status = %d, body = %s", detailResponse.StatusCode, detailBody)
	}
	assertJSONHeaders(t, detailResponse)
	assertOpenAPIResponse(t, http.MethodGet, "/api/owner/invitations/{invitationId}", detailResponse.StatusCode, detailResponse.Header.Get("Content-Type"), detailBody)
	if !bytes.Equal(detailBody, body) {
		t.Errorf("detail body differs from create response:\n%s\n%s", detailBody, body)
	}

	listResponse, listBody := request(t, handler, http.MethodGet, "/api/owner/invitations", "", "")
	if listResponse.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listResponse.StatusCode, listBody)
	}
	assertJSONHeaders(t, listResponse)
	assertOpenAPIResponse(t, http.MethodGet, "/api/owner/invitations", listResponse.StatusCode, listResponse.Header.Get("Content-Type"), listBody)
	var list struct {
		Invitations []json.RawMessage `json:"invitations"`
	}
	if err := json.Unmarshal(listBody, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Invitations) != 1 {
		t.Fatalf("invitations = %d, want 1", len(list.Invitations))
	}
}

func TestOwnerInvitationOptionalFieldsAreOmitted(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t, memory.WithIDGenerator((&sequenceGenerator{values: []string{"id-offline"}}).Next), memory.WithTokenGenerator((&sequenceGenerator{values: []string{"token-offline"}}).Next)))
	bodyIn := `{"name":"Офлайн","durationsMinutes":[30],"formats":["offline"]}`
	response, body := request(t, handler, http.MethodPost, "/api/owner/invitations", bodyIn, "application/json")
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodPost, "/api/owner/invitations", response.StatusCode, response.Header.Get("Content-Type"), body)
	if strings.Contains(string(body), "null") || strings.Contains(string(body), `"ownerPhone"`) || strings.Contains(string(body), `"description"`) || strings.Contains(string(body), `"defaultOfflineLocation"`) {
		t.Fatalf("absent optionals must be omitted: %s", body)
	}
}

func TestValidationEnvelopeHTTP(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))
	bodyIn := `{"name":"   ","description":"` + strings.Repeat("ж", 251) + `","durationsMinutes":[0,16,16,30,30],"formats":["online"],"ownerPhone":"8-999"}`
	response, body := request(t, handler, http.MethodPost, "/api/owner/invitations", bodyIn, "application/json")
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodPost, "/api/owner/invitations", response.StatusCode, response.Header.Get("Content-Type"), body)
	var envelope struct {
		Error struct {
			Code        string `json:"code"`
			Message     string `json:"message"`
			FieldErrors []struct {
				Path string `json:"path"`
				Code string `json:"code"`
			} `json:"fieldErrors"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Error.Code != "validation_failed" || envelope.Error.Message != "Request validation failed" {
		t.Fatalf("error = %+v", envelope.Error)
	}
	want := []struct{ Path, Code string }{
		{"/description", "too_long"},
		{"/durationsMinutes/0", "out_of_range"},
		{"/durationsMinutes/1", "invalid"},
		{"/durationsMinutes/2", "duplicate"},
		{"/durationsMinutes/2", "invalid"},
		{"/durationsMinutes/4", "duplicate"},
		{"/name", "required"},
		{"/ownerPhone", "invalid"},
	}
	if len(envelope.Error.FieldErrors) != len(want) {
		t.Fatalf("fieldErrors = %+v, want %+v", envelope.Error.FieldErrors, want)
	}
	for i := range want {
		if envelope.Error.FieldErrors[i].Path != want[i].Path || envelope.Error.FieldErrors[i].Code != want[i].Code {
			t.Fatalf("fieldErrors = %+v, want %+v", envelope.Error.FieldErrors, want)
		}
	}
}

func TestStrictTransportHTTP(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))
	valid := validCreateBody()
	tests := []struct {
		name        string
		body        string
		contentType string
		status      int
		code        string
		openAPI     bool
	}{
		{"missing content type", valid, "", 415, "unsupported_media_type", true},
		{"wrong content type", valid, "text/plain", 415, "unsupported_media_type", true},
		{"unsupported charset", valid, "application/json; charset=iso-8859-1", 415, "unsupported_media_type", true},
		{"empty body", "", "application/json", 400, "bad_request", true},
		{"whitespace body", "   \n", "application/json", 400, "bad_request", true},
		{"malformed json", `{"name":`, "application/json", 400, "bad_request", true},
		{"trailing data", valid + ` {}`, "application/json", 400, "bad_request", true},
		{"unknown field", strings.TrimSuffix(valid, "}") + `,"mystery":1}`, "application/json", 400, "bad_request", true},
		{"duplicate field", strings.TrimSuffix(valid, "}") + `,"name":"again"}`, "application/json", 400, "bad_request", true},
		{"duration exceeds int32", `{"name":"x","durationsMinutes":[2147483655],"formats":["offline"]}`, "application/json", 400, "bad_request", true},
		{"explicit null field", `{"name":null,"durationsMinutes":[30],"formats":["offline"]}`, "application/json", 400, "bad_request", true},
		{"null in array", `{"name":"x","durationsMinutes":[null],"formats":["offline"]}`, "application/json", 400, "bad_request", true},
		{"wrong field type", `{"name":1,"durationsMinutes":[30],"formats":["offline"]}`, "application/json", 400, "bad_request", true},
		{"root array", `[]`, "application/json", 400, "bad_request", true},
		{"too large", `{"name":"` + strings.Repeat("a", 64*1024) + `"}`, "application/json", 413, "request_too_large", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			response, body := request(t, handler, http.MethodPost, "/api/owner/invitations", tt.body, tt.contentType)
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d, body = %s", response.StatusCode, tt.status, body)
			}
			assertJSONHeaders(t, response)
			if tt.openAPI {
				assertOpenAPIResponse(t, http.MethodPost, "/api/owner/invitations", response.StatusCode, response.Header.Get("Content-Type"), body)
			}
			var envelope struct {
				Error struct {
					Code        string `json:"code"`
					Message     string `json:"message"`
					FieldErrors any    `json:"fieldErrors"`
				} `json:"error"`
			}
			if err := json.Unmarshal(body, &envelope); err != nil {
				t.Fatalf("body is not JSON envelope: %s", body)
			}
			if envelope.Error.Code != tt.code || envelope.Error.Message == "" || envelope.Error.FieldErrors != nil {
				t.Fatalf("envelope = %+v", envelope.Error)
			}
		})
	}
}

type failingStore struct{}

func (failingStore) ListInvitationMeetings(string) ([]domain.Meeting, error) {
	return nil, store.ErrInternal
}

func (failingStore) GetDashboard() (domain.OwnerSchedule, error) {
	return domain.OwnerSchedule{}, store.ErrInternal
}

func (failingStore) GetCalendar(string) (domain.OwnerSchedule, error) {
	return domain.OwnerSchedule{}, store.ErrInternal
}

func (failingStore) GetUpcomingMeetings(string, string) (domain.OwnerSchedule, error) {
	return domain.OwnerSchedule{}, store.ErrInternal
}

func (failingStore) CreateMeeting(string, domain.MeetingCreateInput) (domain.Meeting, error) {
	return domain.Meeting{}, store.ErrInternal
}

func (failingStore) CreateInvitation(domain.CreateInvitationInput) (domain.Invitation, error) {
	return domain.Invitation{}, store.ErrInternal
}
func (failingStore) ListInvitations() ([]domain.Invitation, error) {
	return nil, store.ErrInternal
}
func (failingStore) GetInvitation(string) (domain.Invitation, error) {
	return domain.Invitation{}, store.ErrInternal
}
func (failingStore) UpdateInvitation(string, domain.UpdateInvitationInput) (domain.Invitation, error) {
	return domain.Invitation{}, store.ErrInternal
}
func (failingStore) RevokeInvitation(string) (domain.Invitation, error) {
	return domain.Invitation{}, store.ErrInternal
}
func (failingStore) GetPublicInvitation(string) (domain.PublicInvitation, error) {
	return domain.PublicInvitation{}, store.ErrInternal
}
func (failingStore) GetPublicAvailability(string, string, int) (domain.PublicAvailability, error) {
	return domain.PublicAvailability{}, store.ErrInternal
}

func TestInternalErrorResponses(t *testing.T) {
	t.Parallel()
	handler := testHandler(failingStore{})
	tests := []struct {
		method, path, body, contentType string
		openAPIPath, openAPIMethod      string
	}{
		{http.MethodPost, "/api/owner/invitations", validCreateBody(), "application/json", "/api/owner/invitations", "post"},
		{http.MethodGet, "/api/owner/invitations", "", "", "/api/owner/invitations", "get"},
		{http.MethodGet, "/api/owner/invitations/id-1", "", "", "/api/owner/invitations/{invitationId}", "get"},
		{http.MethodGet, "/api/public/invitations/token-1", "", "", "/api/public/invitations/{token}", "get"},
		{http.MethodGet, "/api/public/invitations/token-1/availability?date=2026-12-22&durationMinutes=60", "", "", "/api/public/invitations/{token}/availability", "get"},
		{http.MethodGet, dashboardPath, "", "", dashboardPath, http.MethodGet},
		{http.MethodGet, upcomingPath, "", "", upcomingPath, http.MethodGet},
		{http.MethodGet, calendarPath, "", "", calendarPath, http.MethodGet},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.openAPIPath, func(t *testing.T) {
			t.Parallel()
			response, body := request(t, handler, tt.method, tt.path, tt.body, tt.contentType)
			if response.StatusCode != http.StatusInternalServerError {
				t.Fatalf("status = %d, body = %s", response.StatusCode, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, tt.openAPIMethod, tt.openAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
			if strings.Contains(string(body), "fieldErrors") || strings.Contains(string(body), "null") {
				t.Fatalf("unsafe error body: %s", body)
			}
			var envelope struct {
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(body, &envelope); err != nil || envelope.Error.Code != "internal_error" || envelope.Error.Message != "Internal server error" {
				t.Fatalf("envelope = %+v err = %v", envelope.Error, err)
			}
		})
	}

	t.Run("entropy failure", func(t *testing.T) {
		t.Parallel()
		storage := testStore(t, memory.WithTokenGenerator(func() (string, error) {
			return "", errors.New("entropy failed secret-token-value")
		}))
		handler := testHandler(storage)
		response, body := request(t, handler, http.MethodPost, "/api/owner/invitations", validCreateBody(), "application/json")
		if response.StatusCode != http.StatusInternalServerError {
			t.Fatalf("status = %d, body = %s", response.StatusCode, body)
		}
		assertJSONHeaders(t, response)
		assertOpenAPIResponse(t, http.MethodPost, "/api/owner/invitations", response.StatusCode, response.Header.Get("Content-Type"), body)
		if strings.Contains(string(body), "secret-token-value") || strings.Contains(string(body), "entropy") {
			t.Fatalf("leaked internal error details: %s", body)
		}
		listResponse, listBody := request(t, handler, http.MethodGet, "/api/owner/invitations", "", "")
		if listResponse.StatusCode != http.StatusOK || string(listBody) != "{\"invitations\":[]}\n" {
			t.Fatalf("store changed after entropy failure: %d %s", listResponse.StatusCode, listBody)
		}
	})
}

func TestPublicInvitationVisibilityAndMissingHTTP(t *testing.T) {
	t.Parallel()
	storage := testStore(t,
		memory.WithClock(fixedClock{now: time.Date(2026, 12, 19, 22, 30, 0, 0, time.UTC)}),
		memory.WithIDGenerator((&sequenceGenerator{values: []string{"id-1"}}).Next),
		memory.WithTokenGenerator((&sequenceGenerator{values: []string{"token-1"}}).Next),
	)
	handler := testHandler(storage)
	createdResponse, createdBody := request(t, handler, http.MethodPost, "/api/owner/invitations", validCreateBody(), "application/json")
	if createdResponse.StatusCode != http.StatusCreated {
		t.Fatalf("create = %d %s", createdResponse.StatusCode, createdBody)
	}
	response, body := request(t, handler, http.MethodGet, "/api/public/invitations/token-1", "", "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("public status = %d, body = %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodGet, "/api/public/invitations/{token}", response.StatusCode, response.Header.Get("Content-Type"), body)
	var public map[string]any
	if err := json.Unmarshal(body, &public); err != nil {
		t.Fatal(err)
	}
	for _, internalField := range []string{"id", "name", "token", "publicPath", "createdAt", "updatedAt", "status"} {
		if _, exists := public[internalField]; exists {
			t.Errorf("public response leaked internal field %q: %s", internalField, body)
		}
	}
	if strings.Contains(string(body), "Подбор времени") || strings.Contains(string(body), "id-1") || strings.Contains(string(body), "token-1") {
		t.Errorf("public response leaked internal value: %s", body)
	}
	if public["ownerTimeZone"] != "Europe/Moscow" || public["startGridMinutes"] != float64(15) || public["revision"] != float64(1) {
		t.Errorf("public metadata = %v", public)
	}
	window := public["bookingWindow"].(map[string]any)
	if window["startDate"] != "2026-12-20" || window["endDate"] != "2027-01-02" {
		t.Errorf("bookingWindow = %v", window)
	}

	for _, test := range []struct {
		path, openAPIPath, code string
		status                  int
	}{
		{"/api/owner/invitations/missing", "/api/owner/invitations/{invitationId}", "invitation_not_found", 404},
		{"/api/public/invitations/missing", "/api/public/invitations/{token}", "invitation_not_found", 404},
	} {
		t.Run(test.path, func(t *testing.T) {
			t.Parallel()
			response, body := request(t, handler, http.MethodGet, test.path, "", "")
			if response.StatusCode != test.status {
				t.Fatalf("status = %d, body = %s", response.StatusCode, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, http.MethodGet, test.openAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
			assertErrorCode(t, body, test.code)
		})
	}

	if _, err := storage.RevokeInvitation("id-1"); err != nil {
		t.Fatal(err)
	}
	revokedResponse, revokedBody := request(t, handler, http.MethodGet, "/api/public/invitations/token-1", "", "")
	if revokedResponse.StatusCode != http.StatusGone {
		t.Fatalf("revoked status = %d, body = %s", revokedResponse.StatusCode, revokedBody)
	}
	assertJSONHeaders(t, revokedResponse)
	assertOpenAPIResponse(t, http.MethodGet, "/api/public/invitations/{token}", revokedResponse.StatusCode, revokedResponse.Header.Get("Content-Type"), revokedBody)
	assertErrorCode(t, revokedBody, "invitation_revoked")
	for _, secret := range []string{"Описание", "Офис", "+79991234567", "Подбор времени"} {
		if strings.Contains(string(revokedBody), secret) {
			t.Errorf("revoked response leaked %q: %s", secret, revokedBody)
		}
	}

	ownerResponse, ownerBody := request(t, handler, http.MethodGet, "/api/owner/invitations/id-1", "", "")
	if ownerResponse.StatusCode != http.StatusOK {
		t.Fatalf("owner revoked detail = %d %s", ownerResponse.StatusCode, ownerBody)
	}
	assertJSONHeaders(t, ownerResponse)
	assertOpenAPIResponse(t, http.MethodGet, "/api/owner/invitations/{invitationId}", ownerResponse.StatusCode, ownerResponse.Header.Get("Content-Type"), ownerBody)
	var revokedOwner map[string]any
	if err := json.Unmarshal(ownerBody, &revokedOwner); err != nil {
		t.Fatal(err)
	}
	if revokedOwner["status"] != "revoked" || revokedOwner["revokedAt"] == nil || revokedOwner["revision"] != float64(2) {
		t.Fatalf("revoked owner detail = %s", ownerBody)
	}
}

func assertErrorCode(t *testing.T, body []byte, code string) {
	t.Helper()
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("invalid error envelope: %s", body)
	}
	if envelope.Error.Code != code {
		t.Fatalf("error code = %q, want %q (body %s)", envelope.Error.Code, code, body)
	}
}

func TestInvitationMethodsHeadAndPaths(t *testing.T) {
	t.Parallel()
	storage := testStore(t,
		memory.WithIDGenerator((&sequenceGenerator{values: []string{"id-1"}}).Next),
		memory.WithTokenGenerator((&sequenceGenerator{values: []string{"token-1"}}).Next),
	)
	handler := testHandler(storage)
	if response, body := request(t, handler, http.MethodPost, "/api/owner/invitations", validCreateBody(), "application/json"); response.StatusCode != http.StatusCreated {
		t.Fatalf("create = %d %s", response.StatusCode, body)
	}

	for _, test := range []struct {
		method, path, openAPIPath string
	}{
		{http.MethodGet, "/api/owner/invitations", "/api/owner/invitations"},
		{http.MethodGet, "/api/owner/invitations/id-1", "/api/owner/invitations/{invitationId}"},
		{http.MethodGet, "/api/public/invitations/token-1", "/api/public/invitations/{token}"},
	} {
		getResponse, getBody := request(t, handler, http.MethodGet, test.path, "", "")
		headResponse, headBody := request(t, handler, http.MethodHead, test.path, "", "")
		if getResponse.StatusCode != http.StatusOK || headResponse.StatusCode != http.StatusOK {
			t.Fatalf("%s GET/HEAD = %d/%d", test.path, getResponse.StatusCode, headResponse.StatusCode)
		}
		if len(headBody) != 0 {
			t.Fatalf("HEAD %s body = %q, want empty", test.path, headBody)
		}
		for _, header := range []string{"Content-Type", "Cache-Control"} {
			if getResponse.Header.Get(header) != headResponse.Header.Get(header) {
				t.Errorf("%s header %s GET/HEAD = %q/%q", test.path, header, getResponse.Header.Get(header), headResponse.Header.Get(header))
			}
		}
		assertJSONHeaders(t, getResponse)
		assertJSONHeaders(t, headResponse)
		assertOpenAPIResponse(t, test.method, test.openAPIPath, getResponse.StatusCode, getResponse.Header.Get("Content-Type"), getBody)
	}

	for _, test := range []struct {
		method, path, allow string
	}{
		{http.MethodPut, "/api/owner/invitations", "GET, HEAD, POST"},
		{http.MethodDelete, "/api/owner/invitations/id-1", "GET, HEAD, PUT"},
		{http.MethodPost, "/api/public/invitations/token-1", "GET, HEAD"},
		{http.MethodOptions, "/api/owner/invitations", "GET, HEAD, POST"},
	} {
		response, body := request(t, handler, test.method, test.path, "", "")
		if response.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("%s %s status = %d, want 405", test.method, test.path, response.StatusCode)
		}
		if response.Header.Get("Allow") != test.allow {
			t.Errorf("%s %s Allow = %q, want %q", test.method, test.path, response.Header.Get("Allow"), test.allow)
		}
		assertJSONHeaders(t, response)
		assertErrorCode(t, body, "method_not_allowed")
	}

	for _, path := range []string{
		"/api", "/api/unknown", "/api/owner/invitations/", "/api/owner/invitations/id-1/",
		"/api/public/invitations/", "/api/public/invitations/token-1/", "/api/public/invitations/a/b",
	} {
		response, body := request(t, handler, http.MethodGet, path, "", "")
		if response.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", path, response.StatusCode)
		}
		assertJSONHeaders(t, response)
		assertErrorCode(t, body, "not_found")
	}
	headResponse, headBody := request(t, handler, http.MethodHead, "/api/missing", "", "")
	if headResponse.StatusCode != http.StatusNotFound || len(headBody) != 0 {
		t.Fatalf("HEAD missing = %d %q", headResponse.StatusCode, headBody)
	}
	assertJSONHeaders(t, headResponse)
}

// assertOpenAPIResponse validates a response against the generated contract.
func assertOpenAPIResponse(t *testing.T, method, path string, status int, contentType string, body []byte) {
	t.Helper()
	contract := loadOpenAPI(t)
	responseSpec := openAPIResponse(t, contract, method, path, status)
	mediaType := strings.TrimSpace(strings.Split(contentType, ";")[0])
	content := responseSpec["content"].(map[string]any)
	media, ok := content[mediaType].(map[string]any)
	if !ok {
		t.Fatalf("media type %q is not declared for %s %s %d", contentType, method, path, status)
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatalf("response body is not JSON: %v (%s)", err, body)
	}
	validateSchema(t, contract, media["schema"].(map[string]any), value, "$")
}

func openAPIResponse(t *testing.T, contract map[string]any, method, path string, status int) map[string]any {
	t.Helper()
	paths := contract["paths"].(map[string]any)
	pathItem, ok := paths[path].(map[string]any)
	if !ok {
		t.Fatalf("path %q is not declared in OpenAPI", path)
	}
	operation, ok := pathItem[strings.ToLower(method)].(map[string]any)
	if !ok {
		t.Fatalf("operation %s %s is not declared in OpenAPI", method, path)
	}
	responses := operation["responses"].(map[string]any)
	responseSpec, ok := responses[strconv.Itoa(status)].(map[string]any)
	if !ok {
		t.Fatalf("status %d is not declared for %s %s", status, method, path)
	}
	return responseSpec
}

func validateSchema(t *testing.T, contract map[string]any, schema map[string]any, value any, path string) {
	t.Helper()
	if ref, ok := schema["$ref"].(string); ok {
		name := strings.TrimPrefix(ref, "#/components/schemas/")
		schemas := contract["components"].(map[string]any)["schemas"].(map[string]any)
		target, ok := schemas[name].(map[string]any)
		if !ok {
			t.Fatalf("unresolved schema ref %q", ref)
		}
		validateSchema(t, contract, target, value, path)
		return
	}
	if discriminator, ok := schema["discriminator"].(map[string]any); ok {
		object, ok := value.(map[string]any)
		if !ok {
			t.Errorf("%s = %T, want discriminated object", path, value)
			return
		}
		property := discriminator["propertyName"].(string)
		variant, _ := object[property].(string)
		mapping := discriminator["mapping"].(map[string]any)
		ref, ok := mapping[variant].(string)
		if !ok {
			t.Errorf("%s.%s = %v, unknown discriminator", path, property, object[property])
			return
		}
		validateSchema(t, contract, map[string]any{"$ref": ref}, value, path)
		return
	}
	if allOf, ok := schema["allOf"].([]any); ok {
		for _, item := range allOf {
			validateSchema(t, contract, item.(map[string]any), value, path)
		}
	}
	if enumValues, ok := schema["enum"].([]any); ok {
		found := false
		for _, candidate := range enumValues {
			if reflect.DeepEqual(candidate, value) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s value %v is not in enum %v", path, value, enumValues)
		}
	}
	schemaType, _ := schema["type"].(string)
	switch schemaType {
	case "":
		if props, ok := schema["properties"].(map[string]any); ok {
			validateObject(t, contract, props, schema, value, path)
		}
	case "object":
		validateObject(t, contract, schema["properties"].(map[string]any), schema, value, path)
	case "array":
		items, ok := value.([]any)
		if !ok {
			t.Errorf("%s = %T, want array", path, value)
			return
		}
		if itemSchema, ok := schema["items"].(map[string]any); ok {
			for index, item := range items {
				validateSchema(t, contract, itemSchema, item, path+"["+strconv.Itoa(index)+"]")
			}
		}
	case "string":
		text, ok := value.(string)
		if !ok {
			t.Errorf("%s = %T, want string", path, value)
			return
		}
		if pattern, ok := schema["pattern"].(string); ok && !regexp.MustCompile(pattern).MatchString(text) {
			t.Errorf("%s = %q does not match %s", path, text, pattern)
		}
		switch schema["format"] {
		case "date":
			if _, err := time.Parse("2006-01-02", text); err != nil {
				t.Errorf("%s = %q, want date", path, text)
			}
		case "date-time":
			if _, err := time.Parse(time.RFC3339, text); err != nil {
				t.Errorf("%s = %q, want date-time", path, text)
			}
		}
	case "integer":
		number, ok := value.(float64)
		if !ok || number != math.Trunc(number) {
			t.Errorf("%s = %T %v, want integer", path, value, value)
		}
	case "number":
		if _, ok := value.(float64); !ok {
			t.Errorf("%s = %T, want number", path, value)
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			t.Errorf("%s = %T, want boolean", path, value)
		}
	case "null":
		if value != nil {
			t.Errorf("%s = %v, want null", path, value)
		}
	}
}

func validateObject(t *testing.T, contract map[string]any, props map[string]any, schema map[string]any, value any, path string) {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Errorf("%s = %T, want object", path, value)
		return
	}
	if required, ok := schema["required"].([]any); ok {
		for _, item := range required {
			name := item.(string)
			if _, exists := object[name]; !exists {
				t.Errorf("%s missing required field %q", path, name)
			}
		}
	}
	for name, propertyValue := range object {
		propertySchema, ok := props[name].(map[string]any)
		if !ok {
			additional, _ := schema["additionalProperties"].(map[string]any)
			not, disallowsAll := additional["not"].(map[string]any)
			if schema["additionalProperties"] == false || (disallowsAll && len(not) == 0) {
				t.Errorf("%s has unexpected field %q", path, name)
			}
			continue
		}
		validateSchema(t, contract, propertySchema, propertyValue, path+"."+name)
	}
}
