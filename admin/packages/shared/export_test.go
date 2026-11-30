package shared

import "net/http"

// SetReportUser makes f the user of the requests of the report (the users
// of the tests are not of the admin's); the one of before back by the
// function returned.
func SetReportUser(f func(r *http.Request) string) (restore func()) {
	old := reportUser
	reportUser = f
	return func() { reportUser = old }
}
