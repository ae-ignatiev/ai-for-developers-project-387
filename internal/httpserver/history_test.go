package httpserver_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestInvitationHistoryHTTP(t *testing.T) {
	t.Parallel()
	handler, _ := newAvailabilityHandler(t)
	const detail = "/api/owner/invitations/id-1"
	const historyPath = detail + "/meetings"
	const operation = "/api/owner/invitations/{invitationId}/meetings"

	cases := []struct {
		handler http.Handler
		path    string
		status  int
		code    string
	}{
		{handler, "/api/owner/invitations/missing/meetings", http.StatusNotFound, "invitation_not_found"},
		{testHandler(failingStore{}), historyPath, http.StatusInternalServerError, "internal_error"},
		{handler, historyPath, http.StatusOK, ""},
	}
	for _, tt := range cases {
		response, body := request(t, tt.handler, http.MethodGet, tt.path, "", "")
		if response.StatusCode != tt.status {
			t.Fatalf("GET %s = %d, want %d: %s", tt.path, response.StatusCode, tt.status, body)
		}
		assertJSONHeaders(t, response)
		assertOpenAPIResponse(t, http.MethodGet, operation, tt.status, response.Header.Get("Content-Type"), body)
		if tt.code != "" {
			assertErrorCode(t, body, tt.code)
		} else if strings.TrimSpace(string(body)) != `{"meetings":[]}` {
			t.Fatalf("empty history = %s", body)
		}
	}

	var want []map[string]any
	for _, payload := range []string{
		strings.Replace(onlineMeetingBody, "T09:00:00", "T10:00:00", 1),
		strings.TrimSuffix(meetingBody, "}") + `,"comment":"У входа"}`,
	} {
		response, body := request(t, handler, http.MethodPost, meetingPath, payload, "application/json")
		if response.StatusCode != http.StatusCreated {
			t.Fatalf("create = %d: %s", response.StatusCode, body)
		}
		var snapshot map[string]any
		if err := json.Unmarshal(body, &snapshot); err != nil {
			t.Fatal(err)
		}
		delete(snapshot, "phoneInstruction")
		snapshot["invitationId"] = "id-1"
		want = append([]map[string]any{snapshot}, want...)
	}
	assertHistory := func() {
		t.Helper()
		response, body := request(t, handler, http.MethodGet, historyPath, "", "")
		if response.StatusCode != http.StatusOK {
			t.Fatalf("history = %d: %s", response.StatusCode, body)
		}
		assertJSONHeaders(t, response)
		assertOpenAPIResponse(t, http.MethodGet, operation, response.StatusCode, response.Header.Get("Content-Type"), body)
		var history struct {
			Meetings []map[string]any `json:"meetings"`
		}
		if err := json.Unmarshal(body, &history); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(history.Meetings, want) {
			t.Fatalf("history = %v, want %v", history.Meetings, want)
		}
	}
	assertHistory()
	updated, body := request(t, handler, http.MethodPut, detail,
		`{"expectedRevision":1,"name":"Обновление","durationsMinutes":[30],"formats":["offline"],"defaultOfflineLocation":"Другой офис"}`,
		"application/json")
	if updated.StatusCode != http.StatusOK {
		t.Fatalf("edit = %d: %s", updated.StatusCode, body)
	}
	assertHistory()
	revoked, body := request(t, handler, http.MethodPost, detail+"/revoke", "", "")
	if revoked.StatusCode != http.StatusOK {
		t.Fatalf("revoke = %d: %s", revoked.StatusCode, body)
	}
	assertHistory()
	head, body := request(t, handler, http.MethodHead, historyPath, "", "")
	if head.StatusCode != http.StatusOK || len(body) != 0 {
		t.Fatalf("HEAD history = %d: %s", head.StatusCode, body)
	}
	assertJSONHeaders(t, head)
	response, body := request(t, handler, http.MethodPost, historyPath, "", "")
	if response.StatusCode != http.StatusMethodNotAllowed || response.Header.Get("Allow") != "GET, HEAD" {
		t.Fatalf("POST history = %d %v: %s", response.StatusCode, response.Header, body)
	}
}
