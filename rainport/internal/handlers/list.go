package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"rainport/internal/domain"
	"rainport/internal/geohash"
)

// parseGeohash validates the required geohash query parameter.
func parseGeohash(r *http.Request) (string, error) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return "", errors.New("malformed query string")
	}
	if query.Has("filter") {
		return "", errors.New("use the geohash query parameter")
	}
	values := query["geohash"]
	if len(values) != 1 {
		return "", errors.New("geohash must be specified exactly once")
	}
	if !geohash.ValidPrefix(values[0]) {
		return "", errors.New("geohash must have 5–7 characters from the geohash alphabet")
	}
	return values[0], nil
}

func isRecent(createdAt, now time.Time) bool {
	return !createdAt.Before(now.Add(-time.Hour)) && !createdAt.After(now)
}

func writeList(w http.ResponseWriter, reports []domain.Report) {
	if reports == nil {
		reports = []domain.Report{}
	}
	writeJSON(w, http.StatusOK, reports)
}
