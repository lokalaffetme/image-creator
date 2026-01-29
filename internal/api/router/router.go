package router

import (
	"database/sql"
	"internal-image-generator/internal/api/handlers/render"
	"internal-image-generator/internal/api/handlers/templates"
	customMiddleware "internal-image-generator/internal/api/middleware"
	"internal-image-generator/internal/metrics"
	renderProcessor "internal-image-generator/internal/render"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	POST_RENDER_ENDPOINT   = "/render"
	GET_TEMPLATES_ENDPOINT = "/templates"
)

func NewRouter(getDb *sql.DB, imgRepo renderProcessor.Storage, renderProcessor *renderProcessor.ImageRenderer, localDirPath string, allowedTokens []string) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	r.Group(func(api chi.Router) {
		api.Handle("/assets/*", http.StripPrefix("/assets/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			http.FileServer(http.Dir("resources/templates")).ServeHTTP(w, r)
		})))

	})

	r.Group(func(api chi.Router) {
		api.Handle("/metrics", promhttp.Handler())
	})

	r.Group(func(api chi.Router) {
		api.Use(customMiddleware.ValidateTokenMiddleWare(allowedTokens))
		api.Use(metrics.CreateMetricsMiddleware)
		api.Post(POST_RENDER_ENDPOINT, render.CreateHandler(getDb, imgRepo, renderProcessor))
		api.Get(GET_TEMPLATES_ENDPOINT, templates.New(getDb))
		api.Handle("/images/*", http.StripPrefix("/images/",
			http.FileServer(http.Dir(localDirPath))))
	})

	return r
}
