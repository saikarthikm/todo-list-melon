package api

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type Item struct {
	ID   uuid.UUID `json:"id"`
	Content string    `json:"content"`
}

type Server struct {
	*mux.Router

	// TODO: Refactor backend to store notes in an sqlite database instead of in-memory
	notes []Item
}

func NewServer() *Server {
	s := &Server{
		Router: mux.NewRouter(),
		notes: []Item{},
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.HandleFunc("/note-items", s.listNoteItems()).Methods("GET")
	s.HandleFunc("/note-items", s.createNoteItem()).Methods("POST")
	s.HandleFunc("/note-items/{id}", s.editNoteItem()).Methods("PUT")
	s.HandleFunc("/note-items/{id}", s.removeNoteItem()).Methods("DELETE")
	s.HandleFunc("/", s.helloWorld())
}

func (s *Server) createNoteItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var i Item
		if err := json.NewDecoder(r.Body).Decode(&i); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return 
		}

		i.ID = uuid.New()
		s.notes = append(s.notes, i)

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(i); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func (s *Server) editNoteItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		idStr := vars["id"]

		id, err := uuid.Parse(idStr)
		if err != nil {
			http.Error(w, "Invalid UUID", http.StatusBadRequest)
			return
		}

		var updated Item
		if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		for i, note := range s.notes {
			if note.ID == id {
				updated.ID = note.ID // Preserve the original ID
				s.notes[i] = updated

				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(updated); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				return
			}
		}

		http.Error(w, "Note not found", http.StatusNotFound)
	}
}


func (s *Server) listNoteItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(s.notes); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func (s *Server) removeNoteItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["id"]
		id, err := uuid.Parse(idStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		for i, item := range s.notes {
			if item.ID == id {
				s.notes = append(s.notes[:i], s.notes[i+1:]...)
				break
			}
		}
	}
}

func(s *Server) helloWorld() http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("Henlo jiiiiiiiii"))
		}
	}

func EnableCors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, DELETE, PUT, OPTIONS")
		if r.Method == "OPTIONS" {
			return
		}
		next.ServeHTTP(w, r)
	})
	
}

// Now that we're done, we attach these to a route/routes so that we handle them as per our logic...