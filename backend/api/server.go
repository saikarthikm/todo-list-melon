package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	_ "github.com/mattn/go-sqlite3"
)

type Item struct {
	ID   uuid.UUID `json:"id"`
	Content string    `json:"content"`
}

type Server struct {
	*mux.Router

	// TODO: Refactor backend to store notes in an sqlite database instead of in-memory
	// notes []Item

	db *sql.DB
}

func NewServer(db *sql.DB) *Server {
	s := &Server{
		Router: mux.NewRouter(),
		db:     db,
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.HandleFunc("/note-items", s.listNoteItems).Methods("GET")
	s.HandleFunc("/note-items", s.createNoteItem()).Methods("POST")
	s.HandleFunc("/note-items/{id}", s.editNoteItem()).Methods("PUT")
	s.HandleFunc("/note-items/{id}", s.removeNoteItem()).Methods("DELETE")
	s.HandleFunc("/", s.helloWorld())
}

func (s *Server) createNoteItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
// func (s *Server) createNoteItem(w http.ResponseWriter, r *http.Request) {
		var i Item
		if err := json.NewDecoder(r.Body).Decode(&i); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return 
		}

		i.ID = uuid.New()

		_, err := s.db.Exec("INSERT INTO notes (id, content) VALUES (?, ?)", i.ID.String(), i.Content)
		if err != nil {
		http.Error(w, "Database insert error", http.StatusInternalServerError)
		return
	}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(i); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func (s *Server) editNoteItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
// func (s *Server) editNoteItem(w http.ResponseWriter, r *http.Request) {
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

		_, err = s.db.Exec("UPDATE notes SET content = ? WHERE id = ?", updated.Content, id.String())
			if err != nil {
				http.Error(w, "Database update error", http.StatusInternalServerError)
			return
		}

		updated.ID = id

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(updated); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

}

func (s *Server) listNoteItems(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query("SELECT id, content FROM notes")
	if err != nil {
		http.Error(w, "Database query error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var notes []Item
	for rows.Next() {
		var idStr, content string
		if err := rows.Scan(&idStr, &content); err != nil {
			http.Error(w, "Error reading from database", http.StatusInternalServerError)
			return
		}

		id, _ := uuid.Parse(idStr)
		notes = append(notes, Item{ID: id, Content: content})
	}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(notes); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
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

		_, err = s.db.Exec("DELETE FROM notes WHERE id = ?", id.String())
		if err != nil {
		http.Error(w, "Database delete error", http.StatusInternalServerError)
		return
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