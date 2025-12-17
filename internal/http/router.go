package http

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type RouteRegistrar interface {
	RegisterRoutes(r chi.Router)
}

func NewRouter(partsHandler RouteRegistrar, laborcostsHandler RouteRegistrar, partsassemblyHandler RouteRegistrar, sumpricesHandler RouteRegistrar, productAssemblyLaborHandler RouteRegistrar, task1Handler RouteRegistrar, task2Handler RouteRegistrar, task3Handler RouteRegistrar) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api", func(api chi.Router) {
		api.Route("/parts", partsHandler.RegisterRoutes)
		api.Route("/laborcosts", laborcostsHandler.RegisterRoutes)
		api.Route("/partsassembly", partsassemblyHandler.RegisterRoutes)
		api.Route("/sumprices", sumpricesHandler.RegisterRoutes)
		api.Route("/product-assembly-labor", productAssemblyLaborHandler.RegisterRoutes)
		api.Route("/task1", task1Handler.RegisterRoutes)
		api.Route("/task2", task2Handler.RegisterRoutes)
		api.Route("/task3", task3Handler.RegisterRoutes)
	})

	workDir, _ := filepath.Abs(".")
	filesDir := http.Dir(filepath.Join(workDir, "web"))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(workDir, "web", "index.html"))
	})

	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api") {
			http.NotFound(w, r)
			return
		}
		fs := http.FileServer(filesDir)
		fs.ServeHTTP(w, r)
	})

	return r
}
