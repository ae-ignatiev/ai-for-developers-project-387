package httpserver_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
)

const (
	meetingOpenAPIPath = "/api/public/invitations/{token}/meetings"
	meetingPath        = "/api/public/invitations/token-1/meetings"
	meetingBody        = `{"expectedRevision":1,"start":"2026-12-22T09:00:00+03:00","durationMinutes":60,"title":" Тема ","wisherName":" Имя ","format":"offline","location":" Кафе "}`
	onlineMeetingBody  = `{"expectedRevision":1,"start":"2026-12-22T09:00:00+03:00","durationMinutes":60,"title":" Тема ","wisherName":" Имя ","format":"online","wisherPhone":"+79990000001"}`
)

type lostMeetingResponse struct {
	*httptest.ResponseRecorder
}

func (lostMeetingResponse) Write([]byte) (int, error) {
	return 0, errors.New("client disconnected")
}

func TestOfflineMeetingCommitsEvenIfResponseIsLostAndDoesNotReplay(t *testing.T) {
	t.Parallel()
	handler, storage := newAvailabilityHandler(t)
	before, body := request(t, handler, http.MethodGet, availabilityPath("?date=2026-12-22&durationMinutes=60"), "", "")
	if before.StatusCode != http.StatusOK || !strings.Contains(string(body), "2026-12-22T09:00:00+03:00") {
		t.Fatalf("initial availability = %d %s", before.StatusCode, body)
	}

	post := httptest.NewRequest(http.MethodPost, meetingPath, strings.NewReader(meetingBody))
	post.Header.Set("Content-Type", "application/json")
	post.Header.Set("Idempotency-Key", "same-value")
	lost := lostMeetingResponse{httptest.NewRecorder()}
	handler.ServeHTTP(lost, post)
	if lost.Code != http.StatusCreated || lost.Body.Len() != 0 {
		t.Fatalf("lost response = %d %s", lost.Code, lost.Body)
	}

	// Give the repeated HTTP request a fresh body, as on a real network retry.
	repeated := httptest.NewRequest(http.MethodPost, meetingPath, strings.NewReader(meetingBody))
	repeated.Header = post.Header.Clone()
	retry := httptest.NewRecorder()
	handler.ServeHTTP(retry, repeated)
	if retry.Code != http.StatusConflict {
		t.Fatalf("retry = %d %s", retry.Code, retry.Body)
	}
	assertOpenAPIResponse(t, http.MethodPost, meetingOpenAPIPath, retry.Code, retry.Header().Get("Content-Type"), retry.Body.Bytes())
	assertErrorCode(t, retry.Body.Bytes(), "slot_unavailable")
	if strings.Contains(retry.Body.String(), "Кафе") || strings.Contains(retry.Body.String(), "09:00") {
		t.Fatalf("conflict revealed booking details: %s", retry.Body)
	}

	history, err := storage.ListInvitationMeetings("id-1")
	if err != nil || len(history) != 1 || history[0].Location != "Кафе" {
		t.Fatalf("committed snapshot = %+v, %v", history, err)
	}
	read, readBody := request(t, handler, http.MethodGet, meetingPath+"/"+history[0].ID, "", "")
	if read.StatusCode != http.StatusNotFound {
		t.Fatalf("public retrieval = %d %s", read.StatusCode, readBody)
	}
	assertErrorCode(t, readBody, "not_found")
	collection, collectionBody := request(t, handler, http.MethodGet, meetingPath, "", "")
	if collection.StatusCode != http.StatusMethodNotAllowed || collection.Header.Get("Allow") != "POST" {
		t.Fatalf("public collection read = %d %v %s", collection.StatusCode, collection.Header, collectionBody)
	}
	assertJSONHeaders(t, collection)
	assertErrorCode(t, collectionBody, "method_not_allowed")
}

func TestMeetingConfirmationHTTP(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		format  string
		input   string
		details map[string]any
	}{
		{"offline", meetingBody, map[string]any{"location": "Кафе"}},
		{"online", onlineMeetingBody, map[string]any{
			"ownerPhone": "+79991234567", "wisherPhone": "+79990000001", "phoneInstruction": "wisher_calls_owner",
		}},
	} {
		t.Run(tt.format, func(t *testing.T) {
			handler, _ := newAvailabilityHandler(t)
			response, body := request(t, handler, http.MethodPost, meetingPath, tt.input, "application/json")
			if response.StatusCode != http.StatusCreated {
				t.Fatalf("create = %d %s", response.StatusCode, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, http.MethodPost, meetingOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
			if response.Header.Get("Location") != "" {
				t.Fatalf("unexpected Location: %q", response.Header.Get("Location"))
			}
			got := map[string]any{}
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}
			delete(got, "id") // Required by the schema; the identifier is opaque.
			want := map[string]any{
				"title": "Тема", "wisherName": "Имя", "format": tt.format,
				"start": "2026-12-22T09:00:00+03:00", "end": "2026-12-22T10:00:00+03:00", "durationMinutes": float64(60),
			}
			for key, value := range tt.details {
				want[key] = value
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("public confirmation = %#v, want %#v", got, want)
			}
		})
	}
}

func TestMeetingFormatValidationHTTP(t *testing.T) {
	t.Parallel()
	handler, storage := newAvailabilityHandler(t)
	for _, tt := range []struct {
		name, input, path, code string
	}{
		{"missing phone", strings.Replace(onlineMeetingBody, `,"wisherPhone":"+79990000001"`, "", 1), "/wisherPhone", "required"},
		{"blank phone", strings.Replace(onlineMeetingBody, "+79990000001", " ", 1), "/wisherPhone", "required"},
		{"local phone", strings.Replace(onlineMeetingBody, "+79990000001", "89990000001", 1), "/wisherPhone", "invalid"},
		{"formatted phone", strings.Replace(onlineMeetingBody, "+79990000001", "+7 999 000-00-01", 1), "/wisherPhone", "invalid"},
		{"online with location", strings.TrimSuffix(onlineMeetingBody, "}") + `,"location":""}`, "/location", "not_allowed"},
		{"offline with phone", strings.TrimSuffix(meetingBody, "}") + `,"wisherPhone":""}`, "/wisherPhone", "not_allowed"},
		{"two formats in one value", strings.Replace(onlineMeetingBody, `"online"`, `"offline,online"`, 1), "/format", "invalid"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			response, body := request(t, handler, http.MethodPost, meetingPath, tt.input, "application/json")
			if response.StatusCode != http.StatusUnprocessableEntity {
				t.Fatalf("create = %d %s", response.StatusCode, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, http.MethodPost, meetingOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
			assertErrorCode(t, body, "validation_failed")
			var envelope struct {
				Error struct {
					FieldErrors []map[string]string `json:"fieldErrors"`
				} `json:"error"`
			}
			if err := json.Unmarshal(body, &envelope); err != nil {
				t.Fatal(err)
			}
			want := []map[string]string{{"path": tt.path, "code": tt.code}}
			if !reflect.DeepEqual(envelope.Error.FieldErrors, want) {
				t.Fatalf("field errors = %v, want %v", envelope.Error.FieldErrors, want)
			}
		})
	}
	history, err := storage.ListInvitationMeetings("id-1")
	if err != nil || len(history) != 0 {
		t.Fatalf("failed requests left Meetings: %+v, %v", history, err)
	}
}

func TestOnlineMeetingIsVisibleInOwnerCalendarWithoutLocation(t *testing.T) {
	t.Parallel()
	handler, _ := newAvailabilityHandler(t)
	response, body := request(t, handler, http.MethodPost, meetingPath, onlineMeetingBody, "application/json")
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create = %d %s", response.StatusCode, body)
	}
	response, body = request(t, handler, http.MethodGet, calendarPath+"?month=2026-12", "", "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("calendar = %d %s", response.StatusCode, body)
	}
	assertOpenAPIResponse(t, http.MethodGet, calendarPath, response.StatusCode, response.Header.Get("Content-Type"), body)
	var calendar struct {
		Meetings []map[string]any `json:"meetings"`
	}
	if err := json.Unmarshal(body, &calendar); err != nil {
		t.Fatal(err)
	}
	if len(calendar.Meetings) != 1 {
		t.Fatalf("expected one Meeting in Calendar: %s", body)
	}
	meeting := calendar.Meetings[0]
	if meeting["format"] != "online" || meeting["invitationId"] != "id-1" ||
		meeting["ownerPhone"] != "+79991234567" || meeting["wisherPhone"] != "+79990000001" {
		t.Fatalf("incomplete online snapshot: %s", body)
	}
	for _, field := range []string{"location", "phoneInstruction"} {
		if _, exists := meeting[field]; exists {
			t.Errorf("unexpected field %q in Owner snapshot: %s", field, body)
		}
	}
}

func TestOfflineMeetingCreateErrorsHTTP(t *testing.T) {
	t.Parallel()
	handler, storage := newAvailabilityHandler(t)
	tests := []struct {
		name        string
		path        string
		body        string
		contentType string
		status      int
		code        string
	}{
		{"missing Invitation", "/api/public/invitations/missing/meetings", meetingBody, "application/json", 404, "invitation_not_found"},
		{"stale revision", meetingPath, strings.Replace(meetingBody, `"expectedRevision":1`, `"expectedRevision":2`, 1), "application/json", 409, "invitation_stale"},
		{"off grid", meetingPath, strings.Replace(meetingBody, "T09:00:00", "T09:01:00", 1), "application/json", 409, "slot_unavailable"},
		{"unknown field", meetingPath, `{"end":"2026-12-22T10:00:00+03:00"}`, "application/json", 400, "bad_request"},
		{"wrong case field", meetingPath, `{"Title":"Тема"}`, "application/json", 400, "bad_request"},
		{"explicit null", meetingPath, `{"location":null}`, "application/json", 400, "bad_request"},
		{"duplicate field", meetingPath, `{"format":"offline","format":"offline"}`, "application/json", 400, "bad_request"},
		{"trailing data", meetingPath, meetingBody + `{}`, "application/json", 400, "bad_request"},
		{"missing offset", meetingPath, strings.Replace(meetingBody, "+03:00", "", 1), "application/json", 400, "bad_request"},
		{"wrong integer type", meetingPath, `{"durationMinutes":30.0}`, "application/json", 400, "bad_request"},
		{"wrong media type", meetingPath, meetingBody, "text/plain", 415, "unsupported_media_type"},
		{"over the limit", meetingPath, strings.Repeat(" ", 65537), "application/json", 413, "request_too_large"},
		{"required location", meetingPath, strings.Replace(meetingBody, `" Кафе "`, `"  "`, 1), "application/json", 422, "validation_failed"},
		{"unoffered duration", meetingPath, strings.Replace(meetingBody, `"durationMinutes":60`, `"durationMinutes":45`, 1), "application/json", 422, "validation_failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, body := request(t, handler, http.MethodPost, tt.path, tt.body, tt.contentType)
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d: %s", response.StatusCode, tt.status, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, http.MethodPost, meetingOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
			assertErrorCode(t, body, tt.code)
		})
	}
	if _, err := storage.RevokeInvitation("id-1"); err != nil {
		t.Fatal(err)
	}
	response, body := request(t, handler, http.MethodPost, meetingPath, meetingBody, "application/json")
	if response.StatusCode != http.StatusGone {
		t.Fatalf("revoked = %d %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodPost, meetingOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
	assertErrorCode(t, body, "invitation_revoked")
	if strings.Contains(string(body), "Офис") || strings.Contains(string(body), "+79991234567") {
		t.Fatalf("revoked response revealed parameters: %s", body)
	}
	history, err := storage.ListInvitationMeetings("id-1")
	if err != nil || len(history) != 0 {
		t.Fatalf("failed requests left Meetings: %+v, %v", history, err)
	}
}

func TestOpenFormSubmissionErrorPrecedenceHTTP(t *testing.T) {
	t.Parallel()
	handler, _ := newAvailabilityHandler(t)
	assertPost := func(path, payload string, status int, code string) {
		t.Helper()
		response, body := request(t, handler, http.MethodPost, path, payload, "application/json")
		if response.StatusCode != status {
			t.Fatalf("submit = %d, want %d: %s", response.StatusCode, status, body)
		}
		assertJSONHeaders(t, response)
		assertOpenAPIResponse(t, http.MethodPost, meetingOpenAPIPath, status, response.Header.Get("Content-Type"), body)
		assertErrorCode(t, body, code)
		for _, private := range []string{"token-1", "Тема", "Кафе", "Офис", "+79991234567", "09:00"} {
			if strings.Contains(string(body), private) {
				t.Fatalf("error revealed %q: %s", private, body)
			}
		}
	}
	response, body := request(t, handler, http.MethodPost, meetingPath, meetingBody, "application/json")
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("book selected slot = %d: %s", response.StatusCode, body)
	}
	unoffered := strings.Replace(meetingBody, `"durationMinutes":60`, `"durationMinutes":45`, 1)
	assertPost("/api/public/invitations/missing/meetings", unoffered, 404, "invitation_not_found")
	assertPost(meetingPath, meetingBody, 409, "slot_unavailable")
	assertPost(meetingPath, unoffered, 422, "validation_failed")

	const detail = "/api/owner/invitations/id-1"
	noOp := strings.TrimSuffix(validCreateBody(), "}") + `,"expectedRevision":1}`
	response, body = request(t, handler, http.MethodPut, detail, noOp, "application/json")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("no-op edit = %d: %s", response.StatusCode, body)
	}
	assertPost(meetingPath, meetingBody, 409, "invitation_stale")
	assertPost(meetingPath, unoffered, 409, "invitation_stale")

	response, body = request(t, handler, http.MethodPost, detail+"/revoke", "", "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("revoke = %d: %s", response.StatusCode, body)
	}
	assertPost(meetingPath, unoffered, 410, "invitation_revoked")
	malformedFields := strings.Replace(meetingBody, `" Кафе "`, `" "`, 1)
	assertPost(meetingPath, malformedFields, 422, "validation_failed")

	response, body = request(t, handler, http.MethodGet, detail+"/meetings", "", "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("history = %d: %s", response.StatusCode, body)
	}
	var history struct {
		Meetings []json.RawMessage `json:"meetings"`
	}
	if err := json.Unmarshal(body, &history); err != nil {
		t.Fatal(err)
	}
	if len(history.Meetings) != 1 {
		t.Fatalf("failed submissions changed the history: %s", body)
	}
}

func TestOfflineMeetingInternalErrorHTTP(t *testing.T) {
	t.Parallel()
	handler := testHandler(failingStore{})
	response, body := request(t, handler, http.MethodPost, meetingPath, meetingBody, "application/json")
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodPost, meetingOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
	assertErrorCode(t, body, "internal_error")
}

func TestOfflineMeetingIDFailureDoesNotCommit(t *testing.T) {
	t.Parallel()
	storage := testStore(t, memory.WithIDGenerator((&sequenceGenerator{values: []string{"invitation", "meeting"}}).Next),
		memory.WithTokenGenerator((&sequenceGenerator{values: []string{"token-1"}}).Next))
	handler := testHandler(storage)
	created, body := request(t, handler, http.MethodPost, "/api/owner/invitations", validCreateBody(), "application/json")
	if created.StatusCode != http.StatusCreated {
		t.Fatalf("create Invitation = %d %s", created.StatusCode, body)
	}
	created, body = request(t, handler, http.MethodPost, meetingPath, meetingBody, "application/json")
	if created.StatusCode != http.StatusCreated {
		t.Fatalf("create first Meeting = %d %s", created.StatusCode, body)
	}
	next := strings.Replace(meetingBody, "T09:00:00", "T10:00:00", 1)
	response, body := request(t, handler, http.MethodPost, meetingPath, next, "application/json")
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("exhausted IDs = %d %s", response.StatusCode, body)
	}
	assertErrorCode(t, body, "internal_error")
	history, err := storage.ListInvitationMeetings("invitation")
	if err != nil || len(history) != 1 {
		t.Fatalf("history after failed ID generation = %+v, %v", history, err)
	}
}
