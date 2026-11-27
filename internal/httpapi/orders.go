package httpapi

import (
	"net/http"

	"github.com/arshamalh/boutique-taraneh/internal/auth"
	"github.com/arshamalh/boutique-taraneh/internal/store"
)

type orderRequest struct {
	Items    []store.CartLine `json:"items"`
	Shipping store.Shipping   `json:"shipping"`
	Note     string           `json:"note"`
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	var req orderRequest
	if !readJSON(w, r, &req) {
		return
	}
	phone, err := auth.NormalizePhone(req.Shipping.Phone)
	if err != nil {
		writeError(w, http.StatusBadRequest, "شماره موبایل گیرنده معتبر نیست")
		return
	}
	req.Shipping.Phone = phone
	o, err := s.store.CreateOrder(r.Context(), userFrom(r.Context()).ID, req.Items, req.Shipping, req.Note)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, o)
}

func (s *Server) myOrders(w http.ResponseWriter, r *http.Request) {
	os, err := s.store.ListOrders(r.Context(), userFrom(r.Context()).ID, "", 50)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, os)
}
