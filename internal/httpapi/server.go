// Package httpapi exposes the JSON API under /api, serves uploaded media under
// /media and the Svelte single-page app for every other path.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/arshamalh/boutique-taraneh/internal/config"
	"github.com/arshamalh/boutique-taraneh/internal/media"
	"github.com/arshamalh/boutique-taraneh/internal/objstore"
	"github.com/arshamalh/boutique-taraneh/internal/store"
)

type Server struct {
	store   *store.Store
	objects objstore.Store
	media   *media.Processor
	cfg     config.Config
	log     *slog.Logger
	spa     fs.FS
	limiter *rateLimiter
}

func New(st *store.Store, objects objstore.Store, mp *media.Processor, cfg config.Config, log *slog.Logger, spa fs.FS) *Server {
	return &Server{store: st, objects: objects, media: mp, cfg: cfg, log: log, spa: spa,
		limiter: newRateLimiter(10, 10*time.Minute)}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.store.DB().PingContext(ctx); err != nil {
			http.Error(w, "db down", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok")) //nolint:errcheck
	})

	// Public catalog
	mux.HandleFunc("GET /api/categories", s.listCategories)
	mux.HandleFunc("GET /api/products", s.listProducts)
	mux.HandleFunc("GET /api/products/{slug}", s.getProduct)

	// Accounts
	mux.HandleFunc("POST /api/auth/register", s.register)
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.logout)
	mux.HandleFunc("GET /api/me", s.withUser(s.me))

	// Orders (payment gateway postponed: orders stay pending_payment)
	mux.HandleFunc("POST /api/orders", s.withUser(s.createOrder))
	mux.HandleFunc("GET /api/orders", s.withUser(s.myOrders))

	// Admin
	mux.HandleFunc("GET /api/admin/products", s.withAdmin(s.adminListProducts))
	mux.HandleFunc("GET /api/admin/products/{id}", s.withAdmin(s.adminGetProduct))
	mux.HandleFunc("POST /api/admin/products", s.withAdmin(s.adminCreateProduct))
	mux.HandleFunc("PUT /api/admin/products/{id}", s.withAdmin(s.adminUpdateProduct))
	mux.HandleFunc("DELETE /api/admin/products/{id}", s.withAdmin(s.adminDeleteProduct))
	mux.HandleFunc("POST /api/admin/products/{id}/media", s.withAdmin(s.adminUploadMedia))
	mux.HandleFunc("PUT /api/admin/media/{id}", s.withAdmin(s.adminUpdateMedia))
	mux.HandleFunc("DELETE /api/admin/media/{id}", s.withAdmin(s.adminDeleteMedia))
	mux.HandleFunc("POST /api/admin/categories", s.withAdmin(s.adminSaveCategory))
	mux.HandleFunc("PUT /api/admin/categories/{id}", s.withAdmin(s.adminSaveCategory))
	mux.HandleFunc("DELETE /api/admin/categories/{id}", s.withAdmin(s.adminDeleteCategory))
	mux.HandleFunc("GET /api/admin/orders", s.withAdmin(s.adminListOrders))
	mux.HandleFunc("PATCH /api/admin/orders/{id}", s.withAdmin(s.adminSetOrderStatus))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "مسیر پیدا نشد")
	})

	mux.Handle("GET /media/", http.StripPrefix("/media/", mediaHandler(s.objects)))
	mux.Handle("/", spaHandler(s.spa))

	return s.recoverer(s.logRequests(securityHeaders(mux)))
}

// ---- responses ---------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "خطای داخلی سرور؛ لطفاً دوباره تلاش کنید")
}

// storeError maps store errors to HTTP responses.
func (s *Server) storeError(w http.ResponseWriter, r *http.Request, err error) {
	var stockErr *store.StockError
	switch {
	case errors.As(err, &stockErr):
		msg := "موجودی کافی نیست"
		if stockErr.Name != "" {
			msg = "موجودی «" + stockErr.Name + "» کافی نیست"
		}
		writeJSON(w, http.StatusConflict, map[string]any{"error": msg, "variant_id": stockErr.VariantID, "available": stockErr.Available})
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "پیدا نشد")
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusConflict, "این مورد از قبل وجود دارد")
	case errors.Is(err, store.ErrInvalid):
		writeError(w, http.StatusBadRequest, "اطلاعات وارد شده کامل یا معتبر نیست")
	default:
		s.serverError(w, r, err)
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "درخواست نامعتبر است")
		return false
	}
	return true
}

func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

// ---- middleware ----------------------------------------------------------------

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) { r.status = code; r.ResponseWriter.WriteHeader(code) }

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		if r.URL.Path == "/healthz" {
			return
		}
		s.log.Info("http", "method", r.Method, "path", r.URL.Path, "status", rec.status, "dur", time.Since(start).Round(time.Millisecond))
	})
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.log.Error("panic", "path", r.URL.Path, "panic", v)
				writeError(w, http.StatusInternalServerError, "خطای داخلی سرور")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
