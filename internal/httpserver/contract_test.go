package httpserver_test

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/config"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/memory"
)

func loadOpenAPI(t *testing.T) map[string]any {
	t.Helper()
	data, err := os.ReadFile("../../api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract map[string]any
	if err := json.Unmarshal(data, &contract); err != nil {
		t.Fatal(err)
	}
	return contract
}

type contractCase struct {
	status int
	code   string
	path   string
	body   string
}

func TestDeclaredHTTPContract(t *testing.T) {
	t.Parallel()
	const invitations = "/api/owner/invitations"
	const owner = invitations + "/id-1"
	const public = "/api/public/invitations/token-1"
	const revoke = owner + "/revoke"
	const query = "?date=2026-12-22&durationMinutes=60"
	const noOptionals = `{"name":"Offline","durationsMinutes":[60],"formats":["offline"]}`
	const edit = `{"expectedRevision":1,"name":"Offline","durationsMinutes":[60],"formats":["offline"]}`
	const staleEdit = `{"expectedRevision":2,"name":"Offline","durationsMinutes":[60],"formats":["offline"]}`
	const invalidEdit = `{"expectedRevision":1,"name":"","durationsMinutes":[],"formats":[]}`
	large := strings.Repeat("x", 65537)
	cases := map[string][]contractCase{
		"health":       {{200, "", "/api/healthz", ""}},
		"getDashboard": {{200, "", dashboardPath, ""}, {500, "internal_error", dashboardPath, ""}},
		"getUpcomingMeetings": {
			{200, "", upcomingPath, ""}, {400, "bad_request", upcomingPath + "?from=invalid", ""},
			{422, "validation_failed", upcomingPath + "?from=2026-12-31&to=2026-12-25", ""},
			{500, "internal_error", upcomingPath, ""},
		},
		"getCalendar": {
			{200, "", calendarPath, ""}, {400, "bad_request", calendarPath + "?month=invalid", ""},
			{500, "internal_error", calendarPath, ""},
		},
		"listInvitations": {{200, "", invitations, ""}, {500, "internal_error", invitations, ""}},
		"createInvitation": {
			{201, "", invitations, noOptionals}, {201, "", invitations, validCreateBody()},
			{400, "bad_request", invitations, "null"}, {413, "request_too_large", invitations, large},
			{415, "unsupported_media_type", invitations, noOptionals},
			{422, "validation_failed", invitations, `{}`}, {500, "internal_error", invitations, noOptionals},
		},
		"getInvitation": {
			{200, "", owner, ""}, {404, "invitation_not_found", invitations + "/missing", ""},
			{500, "internal_error", owner, ""},
		},
		"updateInvitation": {
			{200, "", owner, edit}, {400, "bad_request", owner, "null"},
			{404, "invitation_not_found", invitations + "/missing", edit},
			{409, "invitation_stale", owner, staleEdit}, {410, "invitation_revoked", owner, edit},
			{413, "request_too_large", owner, large}, {415, "unsupported_media_type", owner, edit},
			{422, "validation_failed", owner, invalidEdit}, {500, "internal_error", owner, edit},
		},
		"revokeInvitation": {
			{200, "", revoke, ""}, {400, "bad_request", revoke, "{}"},
			{404, "invitation_not_found", invitations + "/missing/revoke", ""},
			{413, "request_too_large", revoke, large}, {500, "internal_error", revoke, ""},
		},
		"getInvitationHistory": {
			{200, "", owner + "/meetings", ""}, {404, "invitation_not_found", invitations + "/missing/meetings", ""},
			{500, "internal_error", owner + "/meetings", ""},
		},
		"getPublicInvitation": {
			{200, "", public, ""}, {404, "invitation_not_found", "/api/public/invitations/missing", ""},
			{410, "invitation_revoked", public, ""}, {500, "internal_error", public, ""},
		},
		"getPublicAvailability": {
			{200, "", public + "/availability" + query, ""},
			{400, "bad_request", public + "/availability", ""},
			{404, "invitation_not_found", "/api/public/invitations/missing/availability" + query, ""},
			{410, "invitation_revoked", public + "/availability" + query, ""},
			{422, "validation_failed", public + "/availability?date=2026-12-22&durationMinutes=15", ""},
			{500, "internal_error", public + "/availability" + query, ""},
		},
		"createMeeting": {
			{201, "", meetingPath, meetingBody}, {201, "", meetingPath, onlineMeetingBody},
			{400, "bad_request", meetingPath, "null"},
			{404, "invitation_not_found", "/api/public/invitations/missing/meetings", meetingBody},
			{409, "invitation_stale", meetingPath, strings.Replace(meetingBody, `"expectedRevision":1`, `"expectedRevision":2`, 1)},
			{409, "slot_unavailable", meetingPath, meetingBody},
			{410, "invitation_revoked", meetingPath, meetingBody}, {413, "request_too_large", meetingPath, large},
			{415, "unsupported_media_type", meetingPath, meetingBody},
			{422, "validation_failed", meetingPath, strings.Replace(meetingBody, `" Тема "`, `""`, 1)},
			{500, "internal_error", meetingPath, meetingBody},
		},
	}
	contract := loadOpenAPI(t)
	for path, item := range contract["paths"].(map[string]any) {
		for method, value := range item.(map[string]any) {
			op := value.(map[string]any)
			id := op["operationId"].(string)
			t.Run(id, func(t *testing.T) {
				responses := op["responses"].(map[string]any)
				covered := make(map[string]bool)
				for index, scenario := range cases[id] {
					t.Run(strconv.Itoa(index)+"-"+strconv.Itoa(scenario.status)+"-"+scenario.code, func(t *testing.T) {
						checkContractCase(t, contract, method, path, scenario)
					})
					covered[strconv.Itoa(scenario.status)] = true
				}
				for status := range responses {
					if !covered[status] {
						t.Errorf("%s %s: declared status %s has no handler test", method, path, status)
					}
				}
			})
			delete(cases, id)
		}
		t.Run("Allow "+path, func(t *testing.T) {
			// Unsupported methods are routed before an OpenAPI operation is selected.
			methods := item.(map[string]any)
			var allowed []string
			for _, method := range []string{"get", "post", "put"} {
				if _, exists := methods[method]; exists {
					allowed = append(allowed, strings.ToUpper(method))
					if method == "get" {
						allowed = append(allowed, http.MethodHead)
					}
				}
			}
			url := strings.NewReplacer("{invitationId}", "id-1", "{token}", "token-1").Replace(path)
			response, body := request(t, testHandler(failingStore{}), http.MethodDelete, url, "", "")
			if response.StatusCode != 405 || response.Header.Get("Allow") != strings.Join(allowed, ", ") {
				t.Fatalf("DELETE %s = %d, Allow: %q, body: %s", url, response.StatusCode, response.Header.Get("Allow"), body)
			}
			assertJSONHeaders(t, response)
			assertErrorCode(t, body, "method_not_allowed")
		})
	}
	for id := range cases {
		t.Errorf("obsolete contract scenarios for operation %s", id)
	}
}

func TestInvitationWithNoFittingDurationContract(t *testing.T) {
	t.Parallel()
	const input = `{"name":"Long Meeting","durationsMinutes":[600],"formats":["offline"]}`
	const edit = `{"expectedRevision":1,"name":"Longer Meeting","durationsMinutes":[615],"formats":["offline"]}`
	handler := testHandler(testStore(t, memory.WithTokenGenerator((&sequenceGenerator{values: []string{"token-1"}}).Next)))
	setupContractRequest(t, handler, "/api/owner/invitations", input, 201)
	checkEmpty := func(duration string) {
		t.Helper()
		result, body := request(t, handler, http.MethodGet, availabilityPath("?date=2026-12-22&durationMinutes="+duration), "", "")
		if result.StatusCode != 200 || !strings.Contains(string(body), `"starts":[]`) {
			t.Fatalf("availability = %d %s, want empty starts for offered duration %s", result.StatusCode, body, duration)
		}
		assertOpenAPIResponse(t, http.MethodGet, availabilityOpenAPIPath, result.StatusCode, result.Header.Get("Content-Type"), body)
	}
	checkEmpty("600")
	list, body := request(t, handler, http.MethodGet, "/api/owner/invitations", "", "")
	if list.StatusCode != 200 {
		t.Fatalf("list = %d %s", list.StatusCode, body)
	}
	var result struct {
		Invitations []struct{ ID string }
	}
	if err := json.Unmarshal(body, &result); err != nil || len(result.Invitations) != 1 {
		t.Fatalf("list = %s: %v", body, err)
	}
	updated, body := request(t, handler, http.MethodPut, "/api/owner/invitations/"+result.Invitations[0].ID, edit, "application/json")
	if updated.StatusCode != 200 {
		t.Fatalf("edit = %d %s", updated.StatusCode, body)
	}
	checkEmpty("615")
}

func checkContractCase(t *testing.T, contract map[string]any, method, path string, scenario contractCase) {
	t.Helper()
	var handler http.Handler
	if scenario.status == 500 {
		handler = testHandler(failingStore{})
	} else if path == "/api/owner/invitations" && method == "post" {
		handler = testHandler(testStore(t))
	} else {
		handler, _ = newAvailabilityHandler(t)
		if scenario.status == 410 {
			setupContractRequest(t, handler, "/api/owner/invitations/id-1/revoke", "", 200)
		}
		if scenario.code == "slot_unavailable" {
			setupContractRequest(t, handler, meetingPath, meetingBody, 201)
		}
	}
	contentType := "application/json"
	if scenario.status == 415 {
		contentType = "text/plain"
	}
	response, body := request(t, handler, strings.ToUpper(method), scenario.path, scenario.body, contentType)
	if response.StatusCode != scenario.status {
		t.Fatalf("status = %d, want %d: %s", response.StatusCode, scenario.status, body)
	}
	assertOpenAPIResponse(t, method, path, response.StatusCode, response.Header.Get("Content-Type"), body)
	spec := openAPIResponse(t, contract, method, path, response.StatusCode)
	headers, _ := spec["headers"].(map[string]any)
	if path != "/api/healthz" {
		assertJSONHeaders(t, response)
		if _, ok := headers["Cache-Control"]; !ok {
			t.Error("non-health response must declare Cache-Control in OpenAPI")
		}
	}
	for name, value := range headers {
		header := value.(map[string]any)
		actual := response.Header.Get(name)
		if header["required"] == true && actual == "" {
			t.Errorf("missing required response header %s", name)
		}
		if actual != "" {
			validateSchema(t, contract, header["schema"].(map[string]any), actual, "header "+name)
		}
	}
	if scenario.code != "" {
		assertErrorCode(t, body, scenario.code)
		if scenario.code != "validation_failed" && strings.Contains(string(body), `"fieldErrors"`) {
			t.Errorf("non-validation error exposed field details: %s", body)
		}
	}
	if method == "get" {
		head, empty := request(t, handler, http.MethodHead, scenario.path, "", "")
		if head.StatusCode != response.StatusCode || len(empty) != 0 {
			t.Errorf("HEAD = %d %q, want %d and empty body", head.StatusCode, empty, response.StatusCode)
		}
		for _, header := range []string{"Content-Type", "Cache-Control"} {
			if head.Header.Get(header) != response.Header.Get(header) {
				t.Errorf("HEAD %s = %q, GET = %q", header, head.Header.Get(header), response.Header.Get(header))
			}
		}
	}
}

func TestAvailabilityContractPreservesRepeatedOffsets(t *testing.T) {
	t.Parallel()
	cfg := config.Defaults()
	cfg.OwnerTimeZone = "America/New_York"
	cfg.WorkingHours["sunday"] = []config.Interval{{Start: "01:00", End: "02:00"}}
	handler := testHandler(memory.New(cfg,
		memory.WithClock(fixedClock{now: time.Date(2026, 11, 1, 4, 30, 0, 0, time.UTC)}),
		memory.WithTokenGenerator((&sequenceGenerator{values: []string{"token-1"}}).Next),
	))
	setupContractRequest(t, handler, "/api/owner/invitations", validCreateBody(), 201)
	response, body := request(t, handler, http.MethodGet, availabilityPath("?date=2026-11-01&durationMinutes=30"), "", "")
	if response.StatusCode != 200 {
		t.Fatalf("availability = %d %s", response.StatusCode, body)
	}
	assertJSONHeaders(t, response)
	assertOpenAPIResponse(t, http.MethodGet, availabilityOpenAPIPath, response.StatusCode, response.Header.Get("Content-Type"), body)
	first := strings.Index(string(body), `"2026-11-01T01:00:00-04:00"`)
	second := strings.Index(string(body), `"2026-11-01T01:00:00-05:00"`)
	if first < 0 || second <= first {
		t.Fatalf("missing or misordered repeated starts: %s", body)
	}
}

func setupContractRequest(t *testing.T, handler http.Handler, path, input string, status int) {
	t.Helper()
	response, body := request(t, handler, http.MethodPost, path, input, "application/json")
	if response.StatusCode != status {
		t.Fatalf("setup POST %s = %d %s, want %d", path, response.StatusCode, body, status)
	}
}
