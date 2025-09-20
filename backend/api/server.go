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
	Position int       `json:"position"`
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
	s.HandleFunc("/note-items/reorder", s.reorderNoteItems()).Methods("POST")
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

		// Get current max position
		var maxPos int
		s.db.QueryRow("SELECT IFNULL(MAX(position), 0) FROM notes").Scan(&maxPos)
		i.Position = maxPos + 1

		_, err := s.db.Exec("INSERT INTO notes (id, content, position) VALUES (?, ?, ?)", i.ID.String(), i.Content, i.Position)
		if err != nil {
			http.Error(w, "Database insert error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(i)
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
	rows, err := s.db.Query("SELECT id, content, position FROM notes ORDER BY position ASC")
	if err != nil {
		http.Error(w, "Database query error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var notes []Item
	for rows.Next() {
		var idStr, content string
		var position int
		if err := rows.Scan(&idStr, &content, &position); err != nil {
			http.Error(w, "Error reading from database", http.StatusInternalServerError)
			return
		}

		id, _ := uuid.Parse(idStr)
		notes = append(notes, Item{ID: id, Content: content, Position: position})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notes)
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

func (s *Server) reorderNoteItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			IDs []string `json:"ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		tx, err := s.db.Begin()
		if err != nil {
			http.Error(w, "Transaction start error", http.StatusInternalServerError)
			return
		}

		for pos, id := range body.IDs {
			_, err := tx.Exec("UPDATE notes SET position = ? WHERE id = ?", pos, id)
			if err != nil {
				tx.Rollback()
				http.Error(w, "Database update error", http.StatusInternalServerError)
				return
			}
		}

		if err := tx.Commit(); err != nil {
			http.Error(w, "Transaction commit error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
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