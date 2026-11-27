package httpapi

import (
	"net/http"
	"strconv"

	"github.com/arshamalh/boutique-taraneh/internal/store"
)

func (s *Server) listCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.store.ListCategories(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, cats)
}

func filterFromQuery(r *http.Request) store.ProductFilter {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}
	return store.ProductFilter{
		CategorySlug: q.Get("category"),
		Query:        q.Get("q"),
		FeaturedOnly: q.Get("featured") == "1",
		Sort:         q.Get("sort"),
		Limit:        limit,
		Offset:       offset,
	}
}

type productPage struct {
	Items []*store.Product `json:"items"`
	Total int              `json:"total"`
}

func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	ps, total, err := s.store.ListProducts(r.Context(), filterFromQuery(r))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, productPage{Items: ps, Total: total})
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	p, err := s.store.GetProduct(r.Context(), r.PathValue("slug"), 0, false)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
