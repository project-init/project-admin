package pages

import (
	"net/http"

	"github.com/a-h/templ"
	templatepages "github.com/project-init/project-admin/frontend/templates/pages"
)

// Home renders the home page.
func Home(w http.ResponseWriter, r *http.Request) {
	templ.Handler(templatepages.Home()).ServeHTTP(w, r)
}
