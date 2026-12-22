package httpserver_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
)

type stepClock struct {
	times []time.Time
	calls int
}

func (c *stepClock) Now() time.Time {
	index := c.calls
	if index >= len(c.times) {
		index = len(c.times) - 1
	}
	now := c.times[index]
	c.calls++
	return now
}

type ownerInvitationJSON struct {
	ID                     string     `json:"id"`
	Status                 string     `json:"status"`
	Revision               int        `json:"revision"`
	PublicPath             string     `json:"publicPath"`
	Name                   string     `json:"name"`
	Description            *string    `json:"description"`
	DurationsMinutes       []int      `json:"durationsMinutes"`
	Formats                []string   `json:"formats"`
	DefaultOfflineLocation *string    `json:"defaultOfflineLocation"`
	OwnerPhone             *string    `json:"ownerPhone"`
	CreatedAt              time.Time  `json:"createdAt"`
	UpdatedAt              time.Time  `json:"updatedAt"`
	RevokedAt              *time.Time `json:"revokedAt"`
}

type errorEnvelopeJSON struct {
	Error struct {
		Code        string `json:"code"`
		Message     string `json:"message"`
		FieldErrors []struct {
			Path string `json:"path"`
			Code string `json:"code"`
		} `json:"fieldErrors"`
	} `json:"error"`
}

func createForWrite(t *testing.T, handler http.Handler) ownerInvitationJSON {
	t.Helper()
	response, body := request(t, handler, http.MethodPost, "/api/owner/invitations", validCreateBody(), "application/json; charset=utf-8")
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", response.StatusCode, body)
	}
	return decodeOwnerInvitation(t, body)
}

func decodeOwnerInvitation(t *testing.T, body []byte) ownerInvitationJSON {
	t.Helper()
	var invitation ownerInvitationJSON
	if err := json.Unmarshal(body, &invitation); err != nil {
		t.Fatalf("decode invitation %s: %v", body, err)
	}
	return invitation
}

func decodeErrorEnvelope(t *testing.T, body []byte) errorEnvelopeJSON {
	t.Helper()
	var envelope errorEnvelopeJSON
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode error envelope %s: %v", body, err)
	}
	return envelope
}

func updateBody(expectedRevision int) string {
	return `{"expectedRevision":` + strconv.Itoa(expectedRevision) +
		`,"name":"  Новое имя  ","durationsMinutes":[45,15],"formats":["offline"],"defaultOfflineLocation":"Дома"}`
}

func detailPath(id string) string {
	return "/api/owner/invitations/" + id
}

func revokePath(id string) string {
	return detailPath(id) + "/revoke"
}

func TestUpdateInvitationHTTP(t *testing.T) {
	t.Parallel()
	createdAt := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	editedAt := time.Date(2026, 12, 20, 9, 30, 0, 0, time.UTC)
	clock := &stepClock{times: []time.Time{createdAt, editedAt}}
	handler := testHandler(testStore(t, memory.WithClock(clock)))
	created := createForWrite(t, handler)

	response, body := request(t, handler, http.MethodPut, detailPath(created.ID), updateBody(created.Revision), "application/json; charset=utf-8")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodPut, "/api/owner/invitations/{invitationId}", response.StatusCode, response.Header.Get("Content-Type"), body)

	edited := decodeOwnerInvitation(t, body)
	if edited.Revision != 2 || edited.Status != "active" {
		t.Fatalf("revision/status = %d/%s, want 2/active", edited.Revision, edited.Status)
	}
	if edited.ID != created.ID || edited.PublicPath != created.PublicPath {
		t.Fatalf("identity changed: %+v", edited)
	}
	if !edited.CreatedAt.Equal(createdAt) || !edited.UpdatedAt.Equal(editedAt) {
		t.Fatalf("timestamps = %v / %v", edited.CreatedAt, edited.UpdatedAt)
	}
	if edited.Name != "Новое имя" {
		t.Fatalf("name = %q", edited.Name)
	}
	if edited.Description != nil || edited.OwnerPhone != nil {
		t.Fatalf("cleared fields survived: %+v", edited)
	}
	if edited.DefaultOfflineLocation == nil || *edited.DefaultOfflineLocation != "Дома" {
		t.Fatalf("location = %v", edited.DefaultOfflineLocation)
	}
	if len(edited.DurationsMinutes) != 2 || edited.DurationsMinutes[0] != 15 || edited.DurationsMinutes[1] != 45 {
		t.Fatalf("durations = %v", edited.DurationsMinutes)
	}
	if len(edited.Formats) != 1 || edited.Formats[0] != "offline" {
		t.Fatalf("formats = %v", edited.Formats)
	}
	if clock.calls != 2 {
		t.Fatalf("clock calls = %d, want 2 (create, edit)", clock.calls)
	}

	detailResponse, detailBody := request(t, handler, http.MethodGet, detailPath(created.ID), "", "")
	if detailResponse.StatusCode != http.StatusOK {
		t.Fatalf("detail status = %d, body = %s", detailResponse.StatusCode, detailBody)
	}
	if detail := decodeOwnerInvitation(t, detailBody); detail.Revision != 2 || detail.Name != "Новое имя" {
		t.Fatalf("detail after edit = %+v", detail)
	}

	token := strings.TrimPrefix(edited.PublicPath, "/i/")
	publicResponse, publicBody := request(t, handler, http.MethodGet, "/api/public/invitations/"+token, "", "")
	if publicResponse.StatusCode != http.StatusOK {
		t.Fatalf("public status = %d, body = %s", publicResponse.StatusCode, publicBody)
	}
	var public struct {
		Revision int      `json:"revision"`
		Formats  []string `json:"formats"`
	}
	if err := json.Unmarshal(publicBody, &public); err != nil {
		t.Fatalf("decode public %s: %v", publicBody, err)
	}
	if public.Revision != 2 || len(public.Formats) != 1 || public.Formats[0] != "offline" {
		t.Fatalf("public after edit = %+v", public)
	}
}

func TestUpdateInvitationStaleRevisionChangesNothing(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	clock := &stepClock{times: []time.Time{now}}
	handler := testHandler(testStore(t, memory.WithClock(clock)))
	created := createForWrite(t, handler)

	response, body := request(t, handler, http.MethodPut, detailPath(created.ID), updateBody(created.Revision+7), "application/json; charset=utf-8")
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodPut, "/api/owner/invitations/{invitationId}", response.StatusCode, response.Header.Get("Content-Type"), body)
	if envelope := decodeErrorEnvelope(t, body); envelope.Error.Code != "invitation_stale" {
		t.Fatalf("error code = %q, want invitation_stale", envelope.Error.Code)
	}
	if clock.calls != 1 {
		t.Fatalf("clock calls = %d, want 1 (stale edit must not write)", clock.calls)
	}

	detailResponse, detailBody := request(t, handler, http.MethodGet, detailPath(created.ID), "", "")
	if detailResponse.StatusCode != http.StatusOK {
		t.Fatalf("detail status = %d", detailResponse.StatusCode)
	}
	if detail := decodeOwnerInvitation(t, detailBody); detail.Revision != 1 || detail.Name != created.Name {
		t.Fatalf("stale edit changed detail: %+v", detail)
	}
}

func TestUpdateInvitationRevokedIsGone(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))
	created := createForWrite(t, handler)
	revokeResponse, revokeBody := request(t, handler, http.MethodPost, revokePath(created.ID), "", "")
	if revokeResponse.StatusCode != http.StatusOK {
		t.Fatalf("revoke status = %d, body = %s", revokeResponse.StatusCode, revokeBody)
	}

	response, body := request(t, handler, http.MethodPut, detailPath(created.ID), updateBody(2), "application/json; charset=utf-8")
	if response.StatusCode != http.StatusGone {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodPut, "/api/owner/invitations/{invitationId}", response.StatusCode, response.Header.Get("Content-Type"), body)
	if envelope := decodeErrorEnvelope(t, body); envelope.Error.Code != "invitation_revoked" {
		t.Fatalf("error code = %q, want invitation_revoked", envelope.Error.Code)
	}

	detailResponse, detailBody := request(t, handler, http.MethodGet, detailPath(created.ID), "", "")
	if detail := decodeOwnerInvitation(t, detailBody); detail.Revision != 2 || detail.Status != "revoked" {
		t.Fatalf("edit changed revoked invitation: %+v (status %d)", detail, detailResponse.StatusCode)
	}
}

func TestUpdateInvitationNotFound(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))
	response, body := request(t, handler, http.MethodPut, detailPath("missing-id"), updateBody(1), "application/json; charset=utf-8")
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertOpenAPIResponse(t, http.MethodPut, "/api/owner/invitations/{invitationId}", response.StatusCode, response.Header.Get("Content-Type"), body)
	if envelope := decodeErrorEnvelope(t, body); envelope.Error.Code != "invitation_not_found" {
		t.Fatalf("error code = %q, want invitation_not_found", envelope.Error.Code)
	}
}

func TestUpdateInvitationRejectsBadRequests(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		body        string
		contentType string
		wantStatus  int
		wantCode    string
		wantPath    string
	}{
		{
			name:        "malformed JSON",
			body:        `{"expectedRevision":`,
			contentType: "application/json; charset=utf-8",
			wantStatus:  http.StatusBadRequest,
			wantCode:    "bad_request",
		},
		{
			name:        "unknown field",
			body:        `{"expectedRevision":1,"name":"Имя","durationsMinutes":[30],"formats":["offline"],"bogus":1}`,
			contentType: "application/json; charset=utf-8",
			wantStatus:  http.StatusBadRequest,
			wantCode:    "bad_request",
		},
		{
			name:        "duration exceeds int32",
			body:        `{"expectedRevision":1,"name":"x","durationsMinutes":[2147483655],"formats":["offline"]}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
			wantCode:    "bad_request",
		},
		{
			name:        "explicit null",
			body:        `{"expectedRevision":1,"name":"Имя","description":null,"durationsMinutes":[30],"formats":["offline"]}`,
			contentType: "application/json; charset=utf-8",
			wantStatus:  http.StatusBadRequest,
			wantCode:    "bad_request",
		},
		{
			name:        "unsupported media type",
			body:        updateBody(1),
			contentType: "text/plain",
			wantStatus:  http.StatusUnsupportedMediaType,
			wantCode:    "unsupported_media_type",
		},
		{
			name:        "body too large",
			body:        `{"expectedRevision":1,"name":"` + strings.Repeat("a", 70000) + `","durationsMinutes":[30],"formats":["offline"]}`,
			contentType: "application/json; charset=utf-8",
			wantStatus:  http.StatusRequestEntityTooLarge,
			wantCode:    "request_too_large",
		},
		{
			name:        "missing expected revision",
			body:        `{"name":"Имя","durationsMinutes":[30],"formats":["offline"]}`,
			contentType: "application/json; charset=utf-8",
			wantStatus:  http.StatusUnprocessableEntity,
			wantCode:    "validation_failed",
			wantPath:    "/expectedRevision",
		},
		{
			name:        "invalid replacement fields",
			body:        `{"expectedRevision":1,"name":"","durationsMinutes":[],"formats":[]}`,
			contentType: "application/json; charset=utf-8",
			wantStatus:  http.StatusUnprocessableEntity,
			wantCode:    "validation_failed",
			wantPath:    "/name",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			handler := testHandler(testStore(t))
			created := createForWrite(t, handler)
			response, body := request(t, handler, http.MethodPut, detailPath(created.ID), tt.body, tt.contentType)
			if response.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", response.StatusCode, tt.wantStatus, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, http.MethodPut, "/api/owner/invitations/{invitationId}", response.StatusCode, response.Header.Get("Content-Type"), body)
			envelope := decodeErrorEnvelope(t, body)
			if envelope.Error.Code != tt.wantCode {
				t.Fatalf("error code = %q, want %q", envelope.Error.Code, tt.wantCode)
			}
			if tt.wantPath != "" {
				found := false
				for _, field := range envelope.Error.FieldErrors {
					if field.Path == tt.wantPath {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("field errors = %+v, want path %q", envelope.Error.FieldErrors, tt.wantPath)
				}
			}
			detailResponse, detailBody := request(t, handler, http.MethodGet, detailPath(created.ID), "", "")
			if detailResponse.StatusCode != http.StatusOK {
				t.Fatalf("detail status = %d", detailResponse.StatusCode)
			}
			if detail := decodeOwnerInvitation(t, detailBody); detail.Revision != 1 || detail.Name != created.Name {
				t.Fatalf("rejected edit changed detail: %+v", detail)
			}
		})
	}
}

func TestUpdateInvitationMethodNotAllowed(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))
	created := createForWrite(t, handler)
	response, body := request(t, handler, http.MethodDelete, detailPath(created.ID), "", "")
	if response.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	if allow := response.Header.Get("Allow"); allow != "GET, HEAD, PUT" {
		t.Fatalf("Allow = %q, want %q", allow, "GET, HEAD, PUT")
	}
	assertJSONHeaders(t, response)
	assertErrorCode(t, body, "method_not_allowed")
}

func TestRevokeInvitationHTTP(t *testing.T) {
	t.Parallel()
	createdAt := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	revokedAt := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	clock := &stepClock{times: []time.Time{createdAt, revokedAt}}
	handler := testHandler(testStore(t, memory.WithClock(clock)))
	created := createForWrite(t, handler)

	response, body := request(t, handler, http.MethodPost, revokePath(created.ID), "", "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodPost, "/api/owner/invitations/{invitationId}/revoke", response.StatusCode, response.Header.Get("Content-Type"), body)

	revoked := decodeOwnerInvitation(t, body)
	if revoked.Status != "revoked" || revoked.Revision != 2 {
		t.Fatalf("status/revision = %s/%d, want revoked/2", revoked.Status, revoked.Revision)
	}
	if revoked.RevokedAt == nil || !revoked.RevokedAt.Equal(revokedAt) || !revoked.UpdatedAt.Equal(revokedAt) {
		t.Fatalf("revokedAt/updatedAt = %v/%v, want %v", revoked.RevokedAt, revoked.UpdatedAt, revokedAt)
	}
	if revoked.PublicPath != created.PublicPath || !revoked.CreatedAt.Equal(createdAt) {
		t.Fatalf("identity changed: %+v", revoked)
	}
	if clock.calls != 2 {
		t.Fatalf("clock calls = %d, want 2 (create, revoke)", clock.calls)
	}

	token := strings.TrimPrefix(created.PublicPath, "/i/")
	publicResponse, publicBody := request(t, handler, http.MethodGet, "/api/public/invitations/"+token, "", "")
	if publicResponse.StatusCode != http.StatusGone {
		t.Fatalf("public status = %d, body = %s", publicResponse.StatusCode, publicBody)
	}
	if envelope := decodeErrorEnvelope(t, publicBody); envelope.Error.Code != "invitation_revoked" {
		t.Fatalf("public error code = %q", envelope.Error.Code)
	}
}

func TestRevokeInvitationIsIdempotent(t *testing.T) {
	t.Parallel()
	createdAt := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	revokedAt := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	clock := &stepClock{times: []time.Time{createdAt, revokedAt}}
	handler := testHandler(testStore(t, memory.WithClock(clock)))
	created := createForWrite(t, handler)

	firstResponse, firstBody := request(t, handler, http.MethodPost, revokePath(created.ID), "", "")
	if firstResponse.StatusCode != http.StatusOK {
		t.Fatalf("first status = %d, body = %s", firstResponse.StatusCode, firstBody)
	}
	secondResponse, secondBody := request(t, handler, http.MethodPost, revokePath(created.ID), "", "")
	if secondResponse.StatusCode != http.StatusOK {
		t.Fatalf("second status = %d, body = %s", secondResponse.StatusCode, secondBody)
	}
	assertOpenAPIResponse(t, http.MethodPost, "/api/owner/invitations/{invitationId}/revoke", secondResponse.StatusCode, secondResponse.Header.Get("Content-Type"), secondBody)

	first := decodeOwnerInvitation(t, firstBody)
	second := decodeOwnerInvitation(t, secondBody)
	if second.Revision != 2 || !second.RevokedAt.Equal(*first.RevokedAt) {
		t.Fatalf("repeat revoke changed state: %+v vs %+v", second, first)
	}
	if clock.calls != 2 {
		t.Fatalf("clock calls = %d, want 2 (repeat revoke must not write)", clock.calls)
	}
}

func TestRevokeInvitationNotFound(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))
	response, body := request(t, handler, http.MethodPost, revokePath("missing-id"), "", "")
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertOpenAPIResponse(t, http.MethodPost, "/api/owner/invitations/{invitationId}/revoke", response.StatusCode, response.Header.Get("Content-Type"), body)
	if envelope := decodeErrorEnvelope(t, body); envelope.Error.Code != "invitation_not_found" {
		t.Fatalf("error code = %q, want invitation_not_found", envelope.Error.Code)
	}
}

func TestRevokeInvitationRequiresEmptyBody(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{name: "object body", body: "{}", wantStatus: http.StatusBadRequest, wantCode: "bad_request"},
		{name: "string body", body: `"x"`, wantStatus: http.StatusBadRequest, wantCode: "bad_request"},
		{name: "whitespace body", body: "  ", wantStatus: http.StatusBadRequest, wantCode: "bad_request"},
		{name: "body too large", body: strings.Repeat("a", 70000), wantStatus: http.StatusRequestEntityTooLarge, wantCode: "request_too_large"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			handler := testHandler(testStore(t))
			created := createForWrite(t, handler)
			response, body := request(t, handler, http.MethodPost, revokePath(created.ID), tt.body, "application/json; charset=utf-8")
			if response.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", response.StatusCode, tt.wantStatus, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, http.MethodPost, "/api/owner/invitations/{invitationId}/revoke", response.StatusCode, response.Header.Get("Content-Type"), body)
			if envelope := decodeErrorEnvelope(t, body); envelope.Error.Code != tt.wantCode {
				t.Fatalf("error code = %q, want %q", envelope.Error.Code, tt.wantCode)
			}
			detailResponse, detailBody := request(t, handler, http.MethodGet, detailPath(created.ID), "", "")
			if detail := decodeOwnerInvitation(t, detailBody); detail.Status != "active" || detail.Revision != 1 {
				t.Fatalf("rejected revoke changed detail: %+v (status %d)", detail, detailResponse.StatusCode)
			}
		})
	}
}

func TestRevokeInvitationMethodNotAllowed(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))
	created := createForWrite(t, handler)
	response, body := request(t, handler, http.MethodGet, revokePath(created.ID), "", "")
	if response.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	if allow := response.Header.Get("Allow"); allow != "POST" {
		t.Fatalf("Allow = %q, want POST", allow)
	}
	assertJSONHeaders(t, response)
	assertErrorCode(t, body, "method_not_allowed")
}

func TestInvitationDetailUnknownSubpathIsNotFound(t *testing.T) {
	t.Parallel()
	handler := testHandler(testStore(t))
	created := createForWrite(t, handler)
	response, body := request(t, handler, http.MethodGet, detailPath(created.ID)+"/other", "", "")
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	if envelope := decodeErrorEnvelope(t, body); envelope.Error.Code != "not_found" {
		t.Fatalf("error code = %q, want not_found", envelope.Error.Code)
	}
}
