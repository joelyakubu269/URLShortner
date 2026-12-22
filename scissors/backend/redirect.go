package main

import (
	"errors"
	"log"
	"net/http"
)

func writeError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrURLNotFound) {
		http.Error(w, ErrURLNotFound.Error(), http.StatusNotFound)
		return
	}
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func (h *Handler) redirectHandler(w http.ResponseWriter, r *http.Request) {
	s, err := h.service.RetrieveURL(r.Context(), r.PathValue("code"))
	if err != nil {
		writeError(w, err)
		return
	}
	if err := h.counter.CountVisit(r, s.ShortCode); err != nil {
		log.Println("count visit:", err)
	}
	http.Redirect(w, r, s.URL, http.StatusFound)
}

func (m *MySQLAdapter) CountVisit(r *http.Request, code string) error {
	_, err := m.q.IncrementAccessCount(r.Context(), code)
	return err
}
