package main

import (
	"net/http"
)

type Handler struct {
	service *URLService
}

func (h *Handler) createHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	originalUrl := r.FormValue("url")
	Shortener, err := h.service.CreateURL(ctx, originalUrl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
}
