package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/eszxcvfd/novel-web-v2/backend/internal/catalog"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type CatalogReader interface {
	List(search, genre string) []catalog.Novel
}

// NewRouter builds the public HTTP surface for the API.
func NewRouter(catalogReader CatalogReader) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(cors)

	router.Get("/healthz", healthHandler)
	router.Route("/api/v1", func(router chi.Router) {
		router.Get("/health", healthHandler)
		router.Get("/novels", novelsHandler(catalogReader))
	})

	return router
}

type healthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

func novelsHandler(catalogReader CatalogReader) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writeJSON(writer, http.StatusOK, struct {
			Data []catalog.Novel `json:"data"`
		}{
			Data: catalogReader.List(request.URL.Query().Get("search"), request.URL.Query().Get("genre")),
		})
	}
}

func healthHandler(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, healthResponse{
		Status:  "ok",
		Service: "novel-web-api",
	})
}

func writeJSON(writer http.ResponseWriter, status int, payload any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(payload)
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Access-Control-Allow-Origin", "*")
		writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		writer.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")

		if request.Method == http.MethodOptions {
			writer.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(writer, request)
	})
}
