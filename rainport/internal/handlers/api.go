package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"rainport/internal/domain"
)

// Pointers distinguish missing/null coordinates from valid zero coordinates.
type createRequest struct {
	Name      string   `json:"name"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

// Repository is the storage contract used by the HTTP handlers.
type Repository interface {
	// Create returns false if the name has already been used.
	Create(name string, userID uuid.UUID, latitude, longitude float64, at time.Time) (domain.Report, bool)
	Get(name string) (domain.Report, bool)
	Delete(name string) bool
	All() []domain.Report
}

type api struct {
	repo Repository
	now  func() time.Time
}

// New wires the routes, clock and repository.
func New(repo Repository, now func() time.Time) http.Handler {
	if now == nil {
		now = time.Now
	}
	a := &api{repo: repo, now: now}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/rainReports", a.create)
	mux.HandleFunc("DELETE /v1/rainReports/{name}", a.delete)
	mux.HandleFunc("GET /v1/rainReports", a.list)
	return withUserIdentity(mux)
}

type userIDContextKey struct{}

// withUserIdentity is a TEST authentication substitute: the header stands for
// an identity already verified by an authentication layer. In a real service,
// that layer must verify credentials instead of trusting a client-supplied ID.
// The handlers still implement authorization; List is public.
func withUserIdentity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.Header.Values("X-User-ID")
		if len(values) == 1 {
			value := strings.TrimSpace(values[0])
			if len(value) == 36 {
				if userID, err := uuid.Parse(value); err == nil {
					ctx := context.WithValue(r.Context(), userIDContextKey{}, userID)
					r = r.WithContext(ctx)
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func currentUserID(r *http.Request) (uuid.UUID, bool) {
	userID, ok := r.Context().Value(userIDContextKey{}).(uuid.UUID)
	return userID, ok
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

// The prepared writer implements the HTTP/JSON error envelope from AIP-193.
func writeError(w http.ResponseWriter, code int, message string) {
	status := "INTERNAL"
	switch code {
	case http.StatusBadRequest:
		status = "INVALID_ARGUMENT"
	case http.StatusUnauthorized:
		status = "UNAUTHENTICATED"
		w.Header().Set("WWW-Authenticate", `Mock realm="rainport"`)
	case http.StatusForbidden:
		status = "PERMISSION_DENIED"
	case http.StatusNotFound:
		status = "NOT_FOUND"
	case http.StatusConflict:
		status = "ALREADY_EXISTS"
	case http.StatusNotImplemented:
		status = "UNIMPLEMENTED"
	}
	writeJSON(w, code, map[string]any{
		"error": map[string]any{
			"code": code, "status": status, "message": message,
			"details": []map[string]string{{
				"@type":  "type.googleapis.com/google.rpc.ErrorInfo",
				"reason": status,
				"domain": "rainport.example.com",
			}},
		},
	})
}

// readJSON accepts exactly one JSON document. Unknown fields are ignored.
func readJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(dst); err != nil {
		return errors.New("request body must be valid JSON")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("request body must contain exactly one JSON document")
	}
	return nil
}

func validCoordinates(latitude, longitude float64) bool {
	return finite(latitude) && finite(longitude) &&
		latitude >= -90 && latitude <= 90 && longitude >= -180 && longitude <= 180
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// canonicalReportName validates the resource name and normalizes its UUID.
func canonicalReportName(name string) (string, error) {
	const prefix = "user-report_"
	id, ok := strings.CutPrefix(name, prefix)
	if ok && len(id) == 36 {
		if parsed, err := uuid.Parse(id); err == nil {
			return prefix + parsed.String(), nil
		}
	}
	return "", errors.New("report name must have the form user-report_<uuid>")
}
