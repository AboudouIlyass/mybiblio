package biblio

import (
	"net/http"
	"os"
)

// CheckGet ensures the request method is GET;
// if not, it sends a 405 error page and stops processing.
func (a *Helpers) CheckGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.ErrorPage(w, http.StatusMethodNotAllowed)
		return
	}
}

// serves static files if the path exists and is not a directory;
// otherwise, it shows 404 or 403 error pages.
func (a *Helpers) StaticsHandler(w http.ResponseWriter, r *http.Request) {
	info, err := os.Stat(r.URL.Path[1:])
	if err != nil {
		a.ErrorPage(w, http.StatusNotFound)
		return
	}
	if info.IsDir() {
		a.ErrorPage(w, http.StatusForbidden)
		return
	}
	http.ServeFile(w, r, r.URL.Path[1:])
}
