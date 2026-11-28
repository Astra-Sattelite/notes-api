package notes

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	store *Store
}

func RegisterRoutes(router chi.Router, db *pgxpool.Pool) {
	s := &Server{store: &Store{db: db}}

	router.Post("/notes", s.createNote)
	router.Get("/notes/{id}", s.getNote)
}

// createNote godoc
// @Summary     Create a note
// @Description Creates a note and returns it with id and created_at
// @Tags        notes
// @Accept      json
// @Produce     json
// @Param       note body notes.CreateNoteRequest true "Note data"
// @Success     201 {object} notes.Note
// @Failure     400 {string} string "bad json or title is required"
// @Failure     500 {string} string "internal error"
// @Router      /notes [post]
func (s *Server) createNote(resp http.ResponseWriter, req *http.Request) {
	// Read JSON from body
	var in CreateNoteRequest
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
		http.Error(resp, "bad json", http.StatusBadRequest)
		return
	}
	if in.Title == "" {
		http.Error(resp, "title is required", http.StatusBadRequest)
		return
	}

	// INSERT note-data into Postgres, and getting it back
	note, err := s.store.Create(req.Context(), in)
	if err != nil {
		log.Println("insert:", err)
		http.Error(resp, "internal error", http.StatusInternalServerError)
		return
	}

	// Giving back Note as JSON
	writeJSON(resp, http.StatusCreated, note)
}

// getNote godoc
// @Summary     Get a note by id
// @Description Returns one note by its id
// @Tags        notes
// @Produce     json
// @Param       id path int true "Note ID" minimum(1) example(1)
// @Success     200 {object} notes.Note
// @Failure     400 {string} string "bad id"
// @Failure     404 {string} string "not found"
// @Failure     500 {string} string "internal error"
// @Router      /notes/{id} [get]
func (s *Server) getNote(resp http.ResponseWriter, req *http.Request) {
	// Get id from URL
	id, err := strconv.ParseInt(chi.URLParam(req, "id"), 10, 64)
	if err != nil {
		http.Error(resp, "bad id", http.StatusBadRequest)
		return
	}

	note, err := s.store.Get(req.Context(), id)
	if errors.Is(err, ErrNotFound) {
		http.Error(resp, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println("select:", err)
		http.Error(resp, "internal error", http.StatusInternalServerError)
		return
	}

	writeJSON(resp, http.StatusOK, note)
}

func writeJSON(resp http.ResponseWriter, status int, value any) {
	resp.Header().Set("Content-Type", "application/json")
	resp.WriteHeader(status)
	json.NewEncoder(resp).Encode(value)
}
