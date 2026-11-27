package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"backend/models"
	"backend/repository"

	"github.com/gorilla/mux"
)

func sendJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// CREATE
func (s *Server) createNoteItem(w http.ResponseWriter, r *http.Request) {
	var item models.Item

	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	item.Content = strings.TrimSpace(item.Content)

	if item.Content == "" {
		http.Error(w, "Content cannot be empty", http.StatusBadRequest)
		return
	}

	createdItem, err := s.repo.Create(item.Content)
	if err != nil {
		http.Error(w, "Failed to create item", http.StatusInternalServerError)
		return
	}

	sendJSON(w, http.StatusCreated, createdItem)
}

// READ ALL
func (s *Server) listNoteItems(w http.ResponseWriter, r *http.Request) {
	items, err := s.repo.GetAll()

	if err != nil {
		http.Error(w, "Failed to retrieve items", http.StatusInternalServerError)
		return
	}

	sendJSON(w, http.StatusOK, items)
}

// UPDATE
func (s *Server) editNoteItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])

	if err != nil || id <= 0 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var item models.Item

	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	item.Content = strings.TrimSpace(item.Content)

	if item.Content == "" {
		http.Error(w, "Content cannot be empty", http.StatusBadRequest)
		return
	}

	updatedItem, err := s.repo.Update(id, item.Content)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Failed to update item", http.StatusInternalServerError)
		return
	}

	sendJSON(w, http.StatusOK, updatedItem)
}

// DELETE
func (s *Server) removeNoteItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])

	if err != nil || id <= 0 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	err = s.repo.Delete(id)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Failed to delete item", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// REORDER
func (s *Server) reorderNoteItems(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []int `json:"ids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if body.IDs == nil {
		http.Error(w, "IDs are required", http.StatusBadRequest)
		return
	}

	err := s.repo.Reorder(body.IDs)

	if errors.Is(err, repository.ErrInvalidReorder) {
		http.Error(w, "Invalid reorder request", http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, "Failed to reorder items", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// HELLO WORLD
func (s *Server) helloWorld(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Henlo jiiiiiiiii"))
}