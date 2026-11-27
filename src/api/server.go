package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Item struct {
    ID       int    `json:"id"`        // SERIAL -> int
    Content  string `json:"content"`
    Position int    `json:"position"`
}

type Server struct {
	// notes []Item
	*mux.Router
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

		// Get current max position
		var maxPos int
		s.db.QueryRow("SELECT COALESCE(MAX(position), 0) FROM notes").Scan(&maxPos)
		i.Position = maxPos + 1

		// Insert and get generated ID
		err := s.db.QueryRow(
			"INSERT INTO notes (content, position) VALUES ($1, $2) RETURNING id",
			i.Content, i.Position,
		).Scan(&i.ID)
		if err != nil {
			http.Error(w, "Database insert error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(i)
	}
}

func (s *Server) editNoteItem() http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idStr := mux.Vars(r)["id"]
        id, err := strconv.Atoi(idStr)
        if err != nil {
            http.Error(w, "Invalid ID", http.StatusBadRequest)
            return
        }

        var updated Item
        if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        _, err = s.db.Exec("UPDATE notes SET content = $1 WHERE id = $2", updated.Content, id)
        if err != nil {
            http.Error(w, "Database update error: "+err.Error(), http.StatusInternalServerError)
            return
        }

        updated.ID = id
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(updated)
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
        var i Item
        if err := rows.Scan(&i.ID, &i.Content, &i.Position); err != nil {
            http.Error(w, "Error reading from database", http.StatusInternalServerError)
            return
        }
        notes = append(notes, i)
    }

    if err := rows.Err(); err != nil {
        http.Error(w, "Error reading from database", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(notes)
}

func (s *Server) removeNoteItem() http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idStr := mux.Vars(r)["id"]
        id, err := strconv.Atoi(idStr)
        if err != nil {
            http.Error(w, "Invalid ID", http.StatusBadRequest)
            return
        }

        _, err = s.db.Exec("DELETE FROM notes WHERE id = $1", id)
        if err != nil {
            http.Error(w, "Database delete error: "+err.Error(), http.StatusInternalServerError)
            return
        }

        w.WriteHeader(http.StatusOK)
    }
}

func (s *Server) reorderNoteItems() http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var body struct {
            IDs []int `json:"ids"`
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
            _, err := tx.Exec("UPDATE notes SET position = $1 WHERE id = $2", pos, id)
            if err != nil {
                tx.Rollback()
                http.Error(w, "Database update error: "+err.Error(), http.StatusInternalServerError)
                return
            }
        }

        if err := tx.Commit(); err != nil {
            http.Error(w, "Transaction commit error: "+err.Error(), http.StatusInternalServerError)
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