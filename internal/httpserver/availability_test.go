package httpserver_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
)

const availabilityOpenAPIPath = "/api/public/invitations/{token}/availability"

// newAvailabilityHandler creates an active Invitation with token "token-1".
func newAvailabilityHandler(t *testing.T) (http.Handler, *memory.Store) {
	t.Helper()
	storage := testStore(t,
		memory.WithIDGenerator((&sequenceGenerator{values: []string{"id-1", "meeting-1", "meeting-2"}}).Next),
		memory.WithTokenGenerator((&sequenceGenerator{values: []string{"token-1"}}).Next),
	)
	handler := testHandler(storage)
	response, body := request(t, handler, http.MethodPost, "/api/owner/invitations", validCreateBody(), "application/json")
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create = %d %s", response.StatusCode, body)
	}
	return handler, storage
}

func availabilityPath(query string) string {
	return "/api/public/invitations/token-1/availability" + query
}

func TestPublicAvailabilityHTTPReturnsFreeOwnerZoneStarts(t *testing.T) {
	t.Parallel()
	handler, _ := newAvailabilityHandler(t)

	response, body := request(t, handler, http.MethodGet, availabilityPath("?date=2026-12-22&durationMinutes=60"), "", "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodGet, availabilityOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)

	var availability struct {
		Revision        int      `json:"revision"`
		Date            string   `json:"date"`
		DurationMinutes int      `json:"durationMinutes"`
		Starts          []string `json:"starts"`
	}
	if err := json.Unmarshal(body, &availability); err != nil {
		t.Fatal(err)
	}
	if availability.Revision != 1 || availability.Date != "2026-12-22" || availability.DurationMinutes != 60 {
		t.Fatalf("meta = %+v", availability)
	}
	if availability.Starts == nil || len(availability.Starts) != 33 {
		t.Fatalf("starts = %v, want 33", availability.Starts)
	}
	if availability.Starts[0] != "2026-12-22T09:00:00+03:00" || availability.Starts[len(availability.Starts)-1] != "2026-12-22T17:00:00+03:00" {
		t.Fatalf("starts bounds = %v", availability.Starts)
	}
	for _, start := range availability.Starts {
		if strings.HasSuffix(start, "Z") {
			t.Fatalf("start %q must carry the Owner offset, not Z", start)
		}
		if _, err := time.Parse(time.RFC3339, start); err != nil {
			t.Fatalf("start %q is not RFC3339: %v", start, err)
		}
	}
	for _, internal := range []string{`"id"`, `"name"`, `"token"`, `"publicPath"`, `"status"`, `"createdAt"`, `"updatedAt"`} {
		if strings.Contains(string(body), internal) {
			t.Fatalf("response leaked internal field %s: %s", internal, body)
		}
	}
	for _, secret := range []string{"token-1", "id-1", "Подбор времени", "+79991234567"} {
		if strings.Contains(string(body), secret) {
			t.Fatalf("response leaked internal value %q: %s", secret, body)
		}
	}

	// A day without free starts returns an empty array, not null.
	emptyResponse, emptyBody := request(t, handler, http.MethodGet, availabilityPath("?date=2026-12-19&durationMinutes=60"), "", "")
	if emptyResponse.StatusCode != http.StatusOK {
		t.Fatalf("empty day status = %d, body = %s", emptyResponse.StatusCode, emptyBody)
	}
	assertOpenAPIResponse(t, http.MethodGet, availabilityOpenAPIPath, emptyResponse.StatusCode, emptyResponse.Header.Get("Content-Type"), emptyBody)
	if !strings.Contains(string(emptyBody), `"starts":[]`) {
		t.Fatalf("empty day body = %s, want starts:[]", emptyBody)
	}

	headResponse, headBody := request(t, handler, http.MethodHead, availabilityPath("?date=2026-12-22&durationMinutes=60"), "", "")
	if headResponse.StatusCode != http.StatusOK || len(headBody) != 0 {
		t.Fatalf("HEAD = %d %q", headResponse.StatusCode, headBody)
	}
	for _, header := range []string{"Content-Type", "Cache-Control"} {
		if response.Header.Get(header) != headResponse.Header.Get(header) {
			t.Errorf("header %s GET/HEAD = %q/%q", header, response.Header.Get(header), headResponse.Header.Get(header))
		}
	}
}

func TestPublicAvailabilityQueryIsStrict(t *testing.T) {
	t.Parallel()
	handler, _ := newAvailabilityHandler(t)
	tests := []struct {
		name  string
		query string
	}{
		{"missing date", "?durationMinutes=60"},
		{"missing duration", "?date=2026-12-22"},
		{"empty query", ""},
		{"extra parameter", "?date=2026-12-22&durationMinutes=60&reason=why"},
		{"malformed escape", "?date=2026-12-22&durationMinutes=60&extra=%ZZ"},
		{"duplicate date", "?date=2026-12-22&date=2026-12-23&durationMinutes=60"},
		{"duplicate duration", "?date=2026-12-22&durationMinutes=60&durationMinutes=30"},
		{"short date", "?date=2026-12-4&durationMinutes=60"},
		{"impossible date", "?date=2026-13-01&durationMinutes=60"},
		{"non-canonical date", "?date=2026-12-22T00:00:00&durationMinutes=60"},
		{"empty date", "?date=&durationMinutes=60"},
		{"non-integer duration", "?date=2026-12-22&durationMinutes=abc"},
		{"fractional duration", "?date=2026-12-22&durationMinutes=60.5"},
		{"empty duration", "?date=2026-12-22&durationMinutes="},
		{"padded duration", "?date=2026-12-22&durationMinutes=%2060"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			response, body := request(t, handler, http.MethodGet, availabilityPath(tt.query), "", "")
			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400, body = %s", response.StatusCode, body)
			}
			assertJSONHeaders(t, response)
			assertOpenAPIResponse(t, http.MethodGet, availabilityOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
			assertErrorCode(t, body, "bad_request")
		})
	}
}

func TestPublicAvailabilityErrors(t *testing.T) {
	t.Parallel()
	handler, _ := newAvailabilityHandler(t)

	t.Run("unknown token", func(t *testing.T) {
		t.Parallel()
		response, body := request(t, handler, http.MethodGet, "/api/public/invitations/missing/availability?date=2026-12-22&durationMinutes=60", "", "")
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, body = %s", response.StatusCode, body)
		}
		assertJSONHeaders(t, response)
		assertOpenAPIResponse(t, http.MethodGet, availabilityOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
		assertErrorCode(t, body, "invitation_not_found")
	})

	t.Run("unoffered duration", func(t *testing.T) {
		t.Parallel()
		response, body := request(t, handler, http.MethodGet, availabilityPath("?date=2026-12-22&durationMinutes=45"), "", "")
		if response.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, body = %s", response.StatusCode, body)
		}
		assertJSONHeaders(t, response)
		assertOpenAPIResponse(t, http.MethodGet, availabilityOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
		var envelope struct {
			Error struct {
				Code        string `json:"code"`
				FieldErrors []struct {
					Path string `json:"path"`
					Code string `json:"code"`
				} `json:"fieldErrors"`
			} `json:"error"`
		}
		if err := json.Unmarshal(body, &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.Error.Code != "validation_failed" || len(envelope.Error.FieldErrors) != 1 ||
			envelope.Error.FieldErrors[0].Path != "/durationMinutes" || envelope.Error.FieldErrors[0].Code != "not_allowed" {
			t.Fatalf("envelope = %+v", envelope.Error)
		}
	})

	t.Run("date outside window", func(t *testing.T) {
		t.Parallel()
		response, body := request(t, handler, http.MethodGet, availabilityPath("?date=2027-01-05&durationMinutes=60"), "", "")
		if response.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, body = %s", response.StatusCode, body)
		}
		assertOpenAPIResponse(t, http.MethodGet, availabilityOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
		if !strings.Contains(string(body), `"starts":[]`) {
			t.Fatalf("body = %s, want starts:[]", body)
		}
	})

	t.Run("wrong method", func(t *testing.T) {
		t.Parallel()
		response, body := request(t, handler, http.MethodPost, availabilityPath("?date=2026-12-22&durationMinutes=60"), "", "")
		if response.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, body = %s", response.StatusCode, body)
		}
		if allow := response.Header.Get("Allow"); allow != "GET, HEAD" {
			t.Fatalf("Allow = %q", allow)
		}
		assertErrorCode(t, body, "method_not_allowed")
	})
}

func TestPublicAvailabilityRevokedHTTP(t *testing.T) {
	t.Parallel()
	handler, storage := newAvailabilityHandler(t)
	if _, err := storage.RevokeInvitation("id-1"); err != nil {
		t.Fatal(err)
	}
	response, body := request(t, handler, http.MethodGet, availabilityPath("?date=2026-12-22&durationMinutes=60"), "", "")
	if response.StatusCode != http.StatusGone {
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodGet, availabilityOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
	assertErrorCode(t, body, "invitation_revoked")
}
