package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/project-init/project-admin/internal/api/healthcheck"
	"github.com/project-init/project-admin/internal/api/pages"
	"github.com/project-init/project-admin/internal/dep"
)

// NewRouter returns the application's HTTP router: its pages, static assets, and operational endpoints.
func NewRouter(_ *dep.Dep) chi.Router {
	mux := chi.NewRouter()
	mux.Use(
		middleware.RequestID,
		middleware.ClientIPFromRemoteAddr,
		middleware.Recoverer,
		middleware.Compress(5),
	)

	mux.Handle("/assets/*", http.StripPrefix("/assets/", http.FileServer(http.Dir("frontend/assets"))))

	mux.Get("/status", healthcheck.HealthCheck)
	mux.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/home", http.StatusFound)
	})
	mux.Get("/home", pages.Home)

	return mux
}
