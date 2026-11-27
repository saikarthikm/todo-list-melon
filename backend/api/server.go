package api

import (
	"net/http"
	"os"

	"backend/repository"

	"github.com/gorilla/mux"
)

type Server struct {
	Router *mux.Router
	repo   *repository.ItemRepository
}

func NewServer(repo *repository.ItemRepository) *Server {
    s := &Server{
        Router: mux.NewRouter(),
        repo:   repo,
    }

    // s.registerRoutes()
    s.routes()

    return s
}

// func (s *Server) registerRoutes() {
// 	// s.Router.Use(EnableCors)
// }

func EnableCors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Use deployed frontend URL, or localhost during development
		origin := os.Getenv("FRONTEND_URL")
		if origin == "" {
			origin = "http://localhost:5173"
		}

		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		// Handle browser preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}