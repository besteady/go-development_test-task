# rainport — авторское решение

Для проверки решения замените содержимое [internal/handlers/handlers.go](internal/handlers/handlers.go)
кодом ниже и запустите `make test` из корня проекта. Хранилище уже реализовано
в [internal/repo/inmem/store.go](internal/repo/inmem/store.go).

```go
package handlers

import (
	"net/http"

	"rainport/internal/domain"
	"rainport/internal/geohash"
)

func (a *api) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "current user is required")
		return
	}

	var input createRequest
	if err := readJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	name, err := canonicalReportName(input.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if input.Latitude == nil || input.Longitude == nil ||
		!validCoordinates(*input.Latitude, *input.Longitude) {
		writeError(w, http.StatusBadRequest, "both coordinates are required and must be within range")
		return
	}

	report, created := a.repo.Create(name, userID, *input.Latitude, *input.Longitude, a.now())
	if !created {
		writeError(w, http.StatusConflict, "report name has already been used")
		return
	}

	writeJSON(w, http.StatusOK, report)
}

func (a *api) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "current user is required")
		return
	}

	name, err := canonicalReportName(r.PathValue("name"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	report, exists := a.repo.Get(name)
	if !exists {
		writeError(w, http.StatusNotFound, "report not found")
		return
	}

	if report.UserID != userID {
		writeError(w, http.StatusForbidden, "only the owner can delete the report")
		return
	}

	if !a.repo.Delete(name) {
		writeError(w, http.StatusNotFound, "report not found")
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}

func (a *api) list(w http.ResponseWriter, r *http.Request) {
	prefix, err := parseGeohash(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	now := a.now()
	var matches []domain.Report
	for _, report := range a.repo.All() {
		if isRecent(report.CreateTime, now) &&
			geohash.Matches(report.Latitude, report.Longitude, prefix) {
			matches = append(matches, report)
		}
	}

	writeList(w, matches)
}
```
