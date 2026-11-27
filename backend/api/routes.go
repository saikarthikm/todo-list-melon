package api

import "net/http"

func (s *Server) routes() {
	s.Router.HandleFunc(
		"/note-items",
		s.listNoteItems,
	).Methods(http.MethodGet)

	s.Router.HandleFunc(
		"/note-items",
		s.createNoteItem,
	).Methods(http.MethodPost)

	s.Router.HandleFunc(
		"/note-items/{id}",
		s.editNoteItem,
	).Methods(http.MethodPut)

	s.Router.HandleFunc(
		"/note-items/{id}",
		s.removeNoteItem,
	).Methods(http.MethodDelete)

	s.Router.HandleFunc(
		"/note-items/reorder",
		s.reorderNoteItems,
	).Methods(http.MethodPost)

	s.Router.HandleFunc(
		"/",
		s.helloWorld,
	).Methods(http.MethodGet)
}