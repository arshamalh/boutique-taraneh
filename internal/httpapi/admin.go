package httpapi

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/arshamalh/boutique-taraneh/internal/media"
	"github.com/arshamalh/boutique-taraneh/internal/store"
)

func (s *Server) adminListProducts(w http.ResponseWriter, r *http.Request) {
	f := filterFromQuery(r)
	if st := r.URL.Query().Get("status"); st != "" {
		f.Statuses = []string{st}
	} else {
		f.Statuses = []string{"draft", "active", "archived"}
	}
	ps, total, err := s.store.ListProducts(r.Context(), f)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, productPage{Items: ps, Total: total})
}

func (s *Server) adminGetProduct(w http.ResponseWriter, r *http.Request) {
	p, err := s.store.GetProduct(r.Context(), "", pathID(r), true)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) adminCreateProduct(w http.ResponseWriter, r *http.Request) {
	var in store.ProductInput
	if !readJSON(w, r, &in) {
		return
	}
	id, err := s.store.CreateProduct(r.Context(), in, "")
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	p, err := s.store.GetProduct(r.Context(), "", id, true)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) adminUpdateProduct(w http.ResponseWriter, r *http.Request) {
	var in store.ProductInput
	if !readJSON(w, r, &in) {
		return
	}
	id := pathID(r)
	if err := s.store.UpdateProduct(r.Context(), id, in); err != nil {
		s.storeError(w, r, err)
		return
	}
	p, err := s.store.GetProduct(r.Context(), "", id, true)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) adminDeleteProduct(w http.ResponseWriter, r *http.Request) {
	paths, err := s.store.DeleteProduct(r.Context(), pathID(r))
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	s.removeObjects(r, paths)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) removeObjects(r *http.Request, keys []string) {
	for _, k := range keys {
		if k == "" {
			continue
		}
		if err := s.objects.Delete(r.Context(), k); err != nil {
			s.log.Warn("could not delete media object", "key", k, "err", err)
		}
	}
}

// adminUploadMedia accepts one or more files in the "files" multipart field.
func (s *Server) adminUploadMedia(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	if _, err := s.store.GetProduct(r.Context(), "", id, true); err != nil {
		s.storeError(w, r, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxUploadMB<<20)
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "فایلی ارسال نشده است")
		return
	}
	var added []store.Media
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				writeError(w, http.StatusRequestEntityTooLarge, "حجم فایل بیش از حد مجاز است")
				return
			}
			writeError(w, http.StatusBadRequest, "آپلود ناقص بود")
			return
		}
		if part.FormName() != "files" || part.FileName() == "" {
			part.Close()
			continue
		}
		_, ext, err := media.Kind(part.FileName())
		if err != nil {
			part.Close()
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		tmp, err := media.SaveTemp(part, ext)
		part.Close()
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				writeError(w, http.StatusRequestEntityTooLarge, "حجم فایل بیش از حد مجاز است")
				return
			}
			s.serverError(w, r, err)
			return
		}
		stored, err := s.media.Ingest(r.Context(), id, part.FileName(), tmp)
		os.Remove(tmp)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		m, err := s.store.AddMedia(r.Context(), id, stored.Kind, stored.Key, stored.Poster, "")
		if err != nil {
			s.removeObjects(r, []string{stored.Key, stored.Poster})
			s.serverError(w, r, err)
			return
		}
		added = append(added, m)
	}
	if len(added) == 0 {
		writeError(w, http.StatusBadRequest, "فایلی ارسال نشده است")
		return
	}
	writeJSON(w, http.StatusCreated, added)
}

func (s *Server) adminUpdateMedia(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Alt       string `json:"alt"`
		SortOrder int    `json:"sort_order"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if err := s.store.UpdateMedia(r.Context(), pathID(r), in.Alt, in.SortOrder); err != nil {
		s.storeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) adminDeleteMedia(w http.ResponseWriter, r *http.Request) {
	keys, err := s.store.DeleteMedia(r.Context(), pathID(r))
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	s.removeObjects(r, keys)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) adminSaveCategory(w http.ResponseWriter, r *http.Request) {
	var c store.Category
	if !readJSON(w, r, &c) {
		return
	}
	c.ID = pathID(r)
	c.Name = strings.TrimSpace(c.Name)
	c.Slug = store.Slugify(c.Slug)
	if c.Name == "" || c.Slug == "product" {
		writeError(w, http.StatusBadRequest, "نام و نامک دسته‌بندی لازم است")
		return
	}
	c, err := s.store.SaveCategory(r.Context(), c)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) adminDeleteCategory(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteCategory(r.Context(), pathID(r)); err != nil {
		s.serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) adminListOrders(w http.ResponseWriter, r *http.Request) {
	os, err := s.store.ListOrders(r.Context(), 0, r.URL.Query().Get("status"), 200)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, os)
}

func (s *Server) adminSetOrderStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status string `json:"status"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if err := s.store.SetOrderStatus(r.Context(), pathID(r), in.Status); err != nil {
		s.storeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
