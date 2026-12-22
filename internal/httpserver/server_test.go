package httpserver_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/httpserver"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/webui"
)

func TestHealth(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(testHandler(testStore(t)))
	defer server.Close()

	response, err := server.Client().Get(server.URL + "/api/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	if contentType := response.Header.Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("content type = %q, want application/json", contentType)
	}
	var body map[string]string
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &body); err != nil {
		t.Fatal(err)
	}
	if len(body) != 1 || body["status"] != "ok" {
		t.Fatalf("body = %v, want only status:ok", body)
	}
	assertOpenAPIResponse(t, http.MethodGet, "/api/healthz", response.StatusCode, response.Header.Get("Content-Type"), data)
}

func TestRouting(t *testing.T) {
	t.Parallel()
	frontend, err := webui.Files()
	if err != nil {
		t.Fatal(err)
	}
	handler := httpserver.New(frontend, testStore(t))
	for _, test := range []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/", http.StatusOK},
		{http.MethodGet, "/api/missing", http.StatusNotFound},
		{http.MethodPost, "/api/healthz", http.StatusMethodNotAllowed},
		{http.MethodGet, "/missing.js", http.StatusNotFound},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			t.Parallel()
			result := httptest.NewRecorder()
			handler.ServeHTTP(result, httptest.NewRequest(test.method, test.path, nil))
			if result.Code != test.status {
				t.Fatalf("status = %d, want %d", result.Code, test.status)
			}
			if test.path == "/" && !strings.Contains(result.Body.String(), "Регистратура") {
				t.Fatal("frontend entry document is missing")
			}
		})
	}
}

func TestSPARoutingBoundary(t *testing.T) {
	t.Parallel()
	frontend := fstest.MapFS{
		"index.html":      {Data: []byte("<html>Регистратура</html>")},
		"assets/app.js":   {Data: []byte("console.log('ok')")},
		"assets/empty.js": {Data: []byte("")},
	}
	handler := httpserver.New(frontend, testStore(t))
	for _, test := range []struct {
		method, path string
		status       int
		contentType  string
		body         string
		allow        string
		errorCode    string
	}{
		{"GET", "/owner", 200, "text/html", "Регистратура", "", ""},
		{"HEAD", "/owner/calendar", 200, "text/html", "", "", ""},
		{"GET", "/owner/invitations/abc", 200, "text/html", "Регистратура", "", ""},
		{"GET", "/i/token", 200, "text/html", "Регистратура", "", ""},
		{"GET", "/unknown/path", 200, "text/html", "Регистратура", "", ""},
		{"GET", "/assets/app.js", 200, "text/javascript", "console.log('ok')", "", ""},
		{"GET", "/assets/missing.js", 404, "", "", "", ""},
		{"HEAD", "/assets/missing.js", 404, "", "", "", ""},
		{"GET", "/missing.css", 404, "", "", "", ""},
		{"GET", "/api/missing", 404, "application/json", "", "", "not_found"},
		{"HEAD", "/api/missing", 404, "application/json", "", "", "not_found"},
		{"GET", "/api/healthz/", 404, "application/json", "", "", "not_found"},
		{"GET", "/api/", 404, "application/json", "", "", "not_found"},
		{"POST", "/owner", 404, "", "", "", ""},
		{"POST", "/api/healthz", 405, "application/json", "", "GET, HEAD", "method_not_allowed"},
		{"HEAD", "/api/healthz", 200, "application/json", "", "", ""},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			t.Parallel()
			result := httptest.NewRecorder()
			handler.ServeHTTP(result, httptest.NewRequest(test.method, test.path, nil))
			response := result.Result()
			defer func() {
				if err := response.Body.Close(); err != nil {
					t.Error(err)
				}
			}()
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != test.status {
				t.Errorf("status = %d, want %d", response.StatusCode, test.status)
			}
			if test.contentType != "" && !strings.HasPrefix(response.Header.Get("Content-Type"), test.contentType) {
				t.Errorf("content type = %q, want prefix %q", response.Header.Get("Content-Type"), test.contentType)
			}
			if test.body != "" && !strings.Contains(string(body), test.body) {
				t.Errorf("body = %q, want %q", body, test.body)
			}
			if test.method == http.MethodHead && len(body) != 0 {
				t.Errorf("HEAD body = %q, want empty", body)
			}
			if test.allow != "" && response.Header.Get("Allow") != test.allow {
				t.Errorf("Allow = %q, want %q", response.Header.Get("Allow"), test.allow)
			}
			if strings.HasPrefix(test.path, "/api/") && test.status >= 400 {
				if test.method != http.MethodHead {
					var payload struct {
						Error struct {
							Code    string `json:"code"`
							Message string `json:"message"`
						} `json:"error"`
					}
					if err := json.Unmarshal(body, &payload); err != nil {
						t.Errorf("API error is not a JSON envelope: %q", body)
					} else if payload.Error.Code != test.errorCode || payload.Error.Message == "" {
						t.Errorf("API error = %+v, want code %q with message", payload.Error, test.errorCode)
					}
				}
				if cache := response.Header.Get("Cache-Control"); cache != "no-store" {
					t.Errorf("API error Cache-Control = %q, want no-store", cache)
				}
			}
			if test.status >= 400 && !strings.HasPrefix(test.path, "/api/") && strings.Contains(string(body), "Регистратура") {
				t.Errorf("error response unexpectedly served entry document: %q", body)
			}
			if test.path == "/api/healthz" && response.StatusCode == http.StatusOK {
				if cache := response.Header.Get("Cache-Control"); cache == "no-store" {
					t.Error("health success contract must remain unchanged")
				}
			}
		})
	}
}
