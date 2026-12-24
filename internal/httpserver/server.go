// Package httpserver serves the health API and frontend on the same origin.
package httpserver

import (
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/domain"
	"github.com/ae-ignatiev/ai-for-developers-project-386/internal/store"
)

type server struct {
	frontend fs.FS
	static   http.Handler
	store    store.Store
}

// New builds the application handler with the supplied static frontend and Store.
func New(frontend fs.FS, storage store.Store) http.Handler {
	return &server{
		frontend: frontend,
		static:   http.FileServer(http.FS(frontend)),
		store:    storage,
	}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
		s.serveAPI(w, r)
		return
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		notFound(w, r)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if r.URL.Path == "/" {
		name = "index.html"
	}
	if entry, err := fs.Stat(s.frontend, name); err == nil && !entry.IsDir() {
		if name == "index.html" {
			w.Header().Set("Cache-Control", "no-cache")
		}
		s.static.ServeHTTP(w, r)
		return
	}
	if path.Ext(r.URL.Path) != "" {
		notFound(w, r)
		return
	}
	index, err := fs.ReadFile(s.frontend, "index.html")
	if err != nil {
		notFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(index)))
	if r.Method == http.MethodGet {
		_, _ = w.Write(index)
	}
}

func (s *server) serveAPI(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/api/healthz":
		s.serveHealth(w, r)
	case r.URL.Path == "/api/owner/dashboard":
		s.serveDashboard(w, r)
	case r.URL.Path == "/api/owner/upcoming-meetings":
		s.serveUpcomingMeetings(w, r)
	case r.URL.Path == "/api/owner/calendar":
		s.serveCalendar(w, r)
	case r.URL.Path == "/api/owner/invitations":
		s.serveInvitationCollection(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/owner/invitations/"):
		rest := strings.TrimPrefix(r.URL.Path, "/api/owner/invitations/")
		id, action, hasAction := strings.Cut(rest, "/")
		if id == "" {
			notFoundAPI(w, r)
			return
		}
		if !hasAction {
			s.serveInvitationDetail(w, r, id)
			return
		}
		if action == "revoke" {
			s.revokeInvitation(w, r, id)
			return
		}
		if action == "meetings" {
			s.serveInvitationHistory(w, r, id)
			return
		}
		notFoundAPI(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/public/invitations/"):
		rest := strings.TrimPrefix(r.URL.Path, "/api/public/invitations/")
		token, suffix, hasSuffix := strings.Cut(rest, "/")
		if token == "" {
			notFoundAPI(w, r)
			return
		}
		switch {
		case !hasSuffix:
			s.servePublicInvitation(w, r, token)
		case suffix == "availability":
			s.servePublicAvailability(w, r, token)
		case suffix == "meetings":
			s.createMeeting(w, r, token)
		default:
			notFoundAPI(w, r)
		}
	default:
		notFoundAPI(w, r)
	}
}

func (s *server) serveHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeMethodNotAllowed(w, r, "GET, HEAD")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = io.WriteString(w, "{\"status\":\"ok\"}\n")
	}
}

func (s *server) serveInvitationCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		invitations, err := s.store.ListInvitations()
		if err != nil {
			writeInternalError(w, r)
			return
		}
		response := make([]ownerInvitationResponse, 0, len(invitations))
		for _, invitation := range invitations {
			response = append(response, toOwnerInvitationResponse(invitation))
		}
		writeJSON(w, r, http.StatusOK, invitationListResponse{Invitations: response}, true)
	case http.MethodPost:
		s.createInvitation(w, r)
	default:
		writeMethodNotAllowed(w, r, "GET, HEAD, POST")
	}
}

type invitationParametersRequest struct {
	Name                   string          `json:"name"`
	Description            *string         `json:"description"`
	DurationsMinutes       []int32         `json:"durationsMinutes"`
	Formats                []domain.Format `json:"formats"`
	DefaultOfflineLocation *string         `json:"defaultOfflineLocation"`
	OwnerPhone             *string         `json:"ownerPhone"`
}

func (request invitationParametersRequest) parameters() domain.InvitationParameters {
	durations := make([]int, len(request.DurationsMinutes))
	for i, duration := range request.DurationsMinutes {
		durations[i] = int(duration)
	}
	return domain.InvitationParameters{
		Name:                   request.Name,
		Description:            request.Description,
		DurationsMinutes:       durations,
		Formats:                request.Formats,
		DefaultOfflineLocation: request.DefaultOfflineLocation,
		OwnerPhone:             request.OwnerPhone,
	}
}

func (s *server) createInvitation(w http.ResponseWriter, r *http.Request) {
	var request invitationParametersRequest
	if !readJSONRequest(w, r, &request) {
		return
	}
	input := request.parameters()
	invitation, err := s.store.CreateInvitation(input)
	if err != nil {
		var validation *domain.ValidationError
		if errors.As(err, &validation) {
			writeValidationError(w, r, validation)
			return
		}
		writeInternalError(w, r)
		return
	}
	writeJSON(w, r, http.StatusCreated, toOwnerInvitationResponse(invitation), true)
}

func isJSONContentType(header string) bool {
	mediaType, params, err := mime.ParseMediaType(header)
	if err != nil || mediaType != "application/json" {
		return false
	}
	for key, value := range params {
		if key != "charset" || !strings.EqualFold(value, "utf-8") {
			return false
		}
	}
	return true
}

func (s *server) serveInvitationDetail(w http.ResponseWriter, r *http.Request, id string) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		invitation, err := s.store.GetInvitation(id)
		if err != nil {
			if errors.Is(err, domain.ErrInvitationNotFound) {
				writeAPIError(w, r, http.StatusNotFound, codeInvitationNotFound, "Invitation not found")
				return
			}
			writeInternalError(w, r)
			return
		}
		writeJSON(w, r, http.StatusOK, toOwnerInvitationResponse(invitation), true)
	case http.MethodPut:
		s.updateInvitation(w, r, id)
	default:
		writeMethodNotAllowed(w, r, "GET, HEAD, PUT")
	}
}

type updateInvitationRequest struct {
	invitationParametersRequest
	ExpectedRevision int32 `json:"expectedRevision"`
}

func (s *server) updateInvitation(w http.ResponseWriter, r *http.Request, id string) {
	var request updateInvitationRequest
	if !readJSONRequest(w, r, &request) {
		return
	}
	input := domain.UpdateInvitationInput{
		ExpectedRevision:     int(request.ExpectedRevision),
		InvitationParameters: request.parameters(),
	}
	invitation, err := s.store.UpdateInvitation(id, input)
	if err != nil {
		var validation *domain.ValidationError
		if errors.As(err, &validation) {
			writeValidationError(w, r, validation)
			return
		}
		switch {
		case errors.Is(err, domain.ErrInvitationNotFound):
			writeAPIError(w, r, http.StatusNotFound, codeInvitationNotFound, "Invitation not found")
		case errors.Is(err, domain.ErrInvitationStale):
			writeAPIError(w, r, http.StatusConflict, codeInvitationStale, "Invitation revision changed")
		case errors.Is(err, domain.ErrInvitationRevoked):
			writeAPIError(w, r, http.StatusGone, codeInvitationRevoked, "Invitation revoked")
		default:
			writeInternalError(w, r)
		}
		return
	}
	writeJSON(w, r, http.StatusOK, toOwnerInvitationResponse(invitation), true)
}

func (s *server) revokeInvitation(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, r, "POST")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBodyBytes))
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeAPIError(w, r, http.StatusRequestEntityTooLarge, codeRequestTooLarge, "Request body is too large")
			return
		}
		writeAPIError(w, r, http.StatusBadRequest, codeBadRequest, "Bad request")
		return
	}
	if len(body) != 0 {
		writeAPIError(w, r, http.StatusBadRequest, codeBadRequest, "Body must be empty")
		return
	}
	invitation, err := s.store.RevokeInvitation(id)
	if err != nil {
		if errors.Is(err, domain.ErrInvitationNotFound) {
			writeAPIError(w, r, http.StatusNotFound, codeInvitationNotFound, "Invitation not found")
			return
		}
		writeInternalError(w, r)
		return
	}
	writeJSON(w, r, http.StatusOK, toOwnerInvitationResponse(invitation), true)
}

func (s *server) servePublicInvitation(w http.ResponseWriter, r *http.Request, token string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeMethodNotAllowed(w, r, "GET, HEAD")
		return
	}
	public, err := s.store.GetPublicInvitation(token)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvitationNotFound):
			writeAPIError(w, r, http.StatusNotFound, codeInvitationNotFound, "Invitation not found")
		case errors.Is(err, domain.ErrInvitationRevoked):
			writeAPIError(w, r, http.StatusGone, codeInvitationRevoked, "Invitation revoked")
		default:
			writeInternalError(w, r)
		}
		return
	}
	writeJSON(w, r, http.StatusOK, toPublicInvitationResponse(public), true)
}

// servePublicAvailability lists free public starts for one date and offered
// duration. The query is strict: exactly date and durationMinutes, a canonical
// plainDate, and a signed integer duration.
func (s *server) servePublicAvailability(w http.ResponseWriter, r *http.Request, token string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeMethodNotAllowed(w, r, "GET, HEAD")
		return
	}
	date, durationMinutes, ok := parseAvailabilityQuery(r.URL.RawQuery)
	if !ok {
		writeAPIError(w, r, http.StatusBadRequest, codeBadRequest, "Bad request")
		return
	}
	availability, err := s.store.GetPublicAvailability(token, date, durationMinutes)
	if err != nil {
		var validation *domain.ValidationError
		switch {
		case errors.Is(err, domain.ErrInvitationNotFound):
			writeAPIError(w, r, http.StatusNotFound, codeInvitationNotFound, "Invitation not found")
		case errors.Is(err, domain.ErrInvitationRevoked):
			writeAPIError(w, r, http.StatusGone, codeInvitationRevoked, "Invitation revoked")
		case errors.Is(err, domain.ErrInvalidDate):
			writeAPIError(w, r, http.StatusBadRequest, codeBadRequest, "Bad request")
		case errors.As(err, &validation):
			writeValidationError(w, r, validation)
		default:
			writeInternalError(w, r)
		}
		return
	}
	writeJSON(w, r, http.StatusOK, toPublicAvailabilityResponse(availability), true)
}

func parseAvailabilityQuery(rawQuery string) (string, int, bool) {
	values, err := url.ParseQuery(rawQuery)
	if err != nil || len(values) != 2 {
		return "", 0, false
	}
	dates, hasDate := values["date"]
	durations, hasDuration := values["durationMinutes"]
	if !hasDate || len(dates) != 1 || !hasDuration || len(durations) != 1 {
		return "", 0, false
	}
	date := dates[0]
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil || parsed.Format("2006-01-02") != date {
		return "", 0, false
	}
	durationMinutes, err := strconv.Atoi(durations[0])
	if err != nil {
		return "", 0, false
	}
	return date, durationMinutes, true
}

type invitationListResponse struct {
	Invitations []ownerInvitationResponse `json:"invitations"`
}

type ownerInvitationResponse struct {
	ID                     string     `json:"id"`
	Status                 string     `json:"status"`
	Revision               int        `json:"revision"`
	PublicPath             string     `json:"publicPath"`
	Name                   string     `json:"name"`
	Description            *string    `json:"description,omitempty"`
	DurationsMinutes       []int      `json:"durationsMinutes"`
	Formats                []string   `json:"formats"`
	DefaultOfflineLocation *string    `json:"defaultOfflineLocation,omitempty"`
	OwnerPhone             *string    `json:"ownerPhone,omitempty"`
	CreatedAt              time.Time  `json:"createdAt"`
	UpdatedAt              time.Time  `json:"updatedAt"`
	RevokedAt              *time.Time `json:"revokedAt,omitempty"`
}

func toOwnerInvitationResponse(invitation domain.Invitation) ownerInvitationResponse {
	formats := make([]string, 0, len(invitation.Formats))
	for _, format := range invitation.Formats {
		formats = append(formats, string(format))
	}
	return ownerInvitationResponse{
		ID:                     invitation.ID,
		Status:                 string(invitation.Status),
		Revision:               invitation.Revision,
		PublicPath:             invitation.PublicPath(),
		Name:                   invitation.Name,
		Description:            domain.CloneString(invitation.Description),
		DurationsMinutes:       append([]int(nil), invitation.DurationsMinutes...),
		Formats:                formats,
		DefaultOfflineLocation: domain.CloneString(invitation.DefaultOfflineLocation),
		OwnerPhone:             domain.CloneString(invitation.OwnerPhone),
		CreatedAt:              invitation.CreatedAt.UTC(),
		UpdatedAt:              invitation.UpdatedAt.UTC(),
		RevokedAt:              invitation.RevokedAt,
	}
}

type bookingWindowResponse struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type publicInvitationResponse struct {
	Revision               int                   `json:"revision"`
	Description            *string               `json:"description,omitempty"`
	DurationsMinutes       []int                 `json:"durationsMinutes"`
	Formats                []string              `json:"formats"`
	DefaultOfflineLocation *string               `json:"defaultOfflineLocation,omitempty"`
	OwnerPhone             *string               `json:"ownerPhone,omitempty"`
	OwnerTimeZone          string                `json:"ownerTimeZone"`
	BookingWindow          bookingWindowResponse `json:"bookingWindow"`
	StartGridMinutes       int                   `json:"startGridMinutes"`
}

func toPublicInvitationResponse(public domain.PublicInvitation) publicInvitationResponse {
	formats := make([]string, 0, len(public.Formats))
	for _, format := range public.Formats {
		formats = append(formats, string(format))
	}
	return publicInvitationResponse{
		Revision:               public.Revision,
		Description:            domain.CloneString(public.Description),
		DurationsMinutes:       append([]int(nil), public.DurationsMinutes...),
		Formats:                formats,
		DefaultOfflineLocation: domain.CloneString(public.DefaultOfflineLocation),
		OwnerPhone:             domain.CloneString(public.OwnerPhone),
		OwnerTimeZone:          public.OwnerTimeZone,
		BookingWindow: bookingWindowResponse{
			StartDate: public.BookingWindow.StartDate,
			EndDate:   public.BookingWindow.EndDate,
		},
		StartGridMinutes: public.StartGridMinutes,
	}
}

type publicAvailabilityResponse struct {
	Revision        int      `json:"revision"`
	Date            string   `json:"date"`
	DurationMinutes int      `json:"durationMinutes"`
	Starts          []string `json:"starts"`
}

// toPublicAvailabilityResponse formats starts as RFC3339 with the Owner UTC
// offset, so a UTC Owner renders +00:00 instead of Z.
func toPublicAvailabilityResponse(availability domain.PublicAvailability) publicAvailabilityResponse {
	starts := make([]string, 0, len(availability.Starts))
	for _, start := range availability.Starts {
		starts = append(starts, start.Format("2006-01-02T15:04:05-07:00"))
	}
	return publicAvailabilityResponse{
		Revision:        availability.Revision,
		Date:            availability.Date,
		DurationMinutes: availability.DurationMinutes,
		Starts:          starts,
	}
}

func notFoundAPI(w http.ResponseWriter, r *http.Request) {
	writeAPIError(w, r, http.StatusNotFound, codeNotFound, "Not found")
}

func notFound(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	http.NotFound(w, r)
}
