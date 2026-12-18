// Package api serves the bookmarks HTTP API.
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/lokielse/gostanbul-example/internal/store"
	"github.com/lokielse/gostanbul-example/internal/validate"
)

// New returns the API handler:
//
//	GET    /healthz
//	GET    /bookmarks[?tag=go]
//	POST   /bookmarks
//	GET    /bookmarks/{id}
//	DELETE /bookmarks/{id}
func New(st *store.Store) http.Handler {
	s := &server{store: st}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /bookmarks", s.list)
	mux.HandleFunc("POST /bookmarks", s.create)
	mux.HandleFunc("GET /bookmarks/{id}", s.get)
	mux.HandleFunc("DELETE /bookmarks/{id}", s.delete)
	return mux
}

type server struct{ store *store.Store }

type createRequest struct {
	URL        string           `json:"url"`
	Title      string           `json:"title"`
	Tags       []string         `json:"tags"`
	Visibility store.Visibility `json:"visibility"`
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.List(r.URL.Query().Get("tag")))
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	u, err := validate.URL(req.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	title, err := validate.Title(req.Title)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	tags, err := validate.Tags(req.Tags)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	b, err := s.store.Create(store.Bookmark{URL: u, Title: title, Tags: tags, Visibility: req.Visibility})
	if errors.Is(err, store.ErrDuplicate) {
		writeError(w, http.StatusConflict, err)
		return
	}
	w.Header().Set("Location", "/bookmarks/"+strconv.FormatInt(b.ID, 10))
	writeJSON(w, http.StatusCreated, b)
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	b, err := s.store.Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *server) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.Delete(id); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("id must be a number"))
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
