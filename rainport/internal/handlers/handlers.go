package handlers

import "net/http"

// Create: first require currentUserID(r), otherwise return 401.
// Decode createRequest, validate coordinates and normalize input.Name with canonicalReportName.
// Pass name, userID, coordinates and a.now() to a.repo.Create. An already used name gives 409.
// Ignore userId and createTime supplied by the client.
func (a *api) create(w http.ResponseWriter, r *http.Request) {
	// TODO: implement POST /v1/rainReports.
	writeError(w, http.StatusNotImplemented, "Not implemented.")
}

// Delete: require currentUserID(r), validate r.PathValue("name") with canonicalReportName,
// then load via a.repo.Get.
// No identity: 401. Invalid name: 400. Missing report: 404. Wrong owner: 403.
// Only delete when report.UserID equals userID; successful response is 200 {}.
func (a *api) delete(w http.ResponseWriter, r *http.Request) {
	// TODO: implement DELETE /v1/rainReports/{name}.
	writeError(w, http.StatusNotImplemented, "Not implemented.")
}

// List is public and includes all owners. Validate the required geohash with parseGeohash(r).
// Call a.now() once, then use isRecent(report.CreateTime, now) for each report.
// Use geohash.Matches(report.Latitude, report.Longitude, prefix) from rainport/internal/geohash.
// Pass all matches to writeList.
func (a *api) list(w http.ResponseWriter, r *http.Request) {
	// TODO: implement GET /v1/rainReports.
	writeError(w, http.StatusNotImplemented, "Not implemented.")
}
