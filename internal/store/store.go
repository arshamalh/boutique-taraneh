// Package store is the data-access layer over Postgres.
package store

import (
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/lib/pq"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("already exists")
	ErrOutOfStock = errors.New("out of stock")
	ErrInvalid    = errors.New("invalid input")
)

type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) DB() *sql.DB { return s.db }

// ---- types ----------------------------------------------------------------

type User struct {
	ID           int64     `json:"id"`
	Phone        string    `json:"phone"`
	Name         string    `json:"name"`
	IsAdmin      bool      `json:"is_admin"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Category struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
}

type Media struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"` // image | video
	Path      string `json:"-"`
	URL       string `json:"url"`
	Poster    string `json:"-"`
	PosterURL string `json:"poster_url,omitempty"`
	Alt       string `json:"alt"`
	SortOrder int    `json:"sort_order"`
}

type Variant struct {
	ID    int64  `json:"id"`
	Size  string `json:"size"`
	Color string `json:"color"`
	Stock int    `json:"stock"`
}

type Product struct {
	ID             int64     `json:"id"`
	Slug           string    `json:"slug"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	CategoryID     *int64    `json:"category_id"`
	CategorySlug   string    `json:"category_slug"`
	CategoryName   string    `json:"category_name"`
	Price          int64     `json:"price"`
	CompareAtPrice *int64    `json:"compare_at_price"`
	Status         string    `json:"status"`
	Featured       bool      `json:"featured"`
	Media          []Media   `json:"media"`
	Variants       []Variant `json:"variants"`
	InStock        bool      `json:"in_stock"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ---- helpers --------------------------------------------------------------

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}

var dashes = regexp.MustCompile(`-+`)

// Slugify keeps Persian and Latin letters and digits so product URLs stay
// readable (and searchable) in Persian, e.g. "ست-راحتی-نخی".
func Slugify(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '‌': // zero-width non-joiner, common in Persian: treat as hyphen
			b.WriteRune('-')
		default:
			b.WriteRune('-')
		}
	}
	slug := strings.Trim(dashes.ReplaceAllString(b.String(), "-"), "-")
	if r := []rune(slug); len(r) > 80 {
		slug = strings.Trim(string(r[:80]), "-")
	}
	if slug == "" {
		slug = "product"
	}
	return slug
}

func mediaURL(path string) string {
	if path == "" {
		return ""
	}
	return "/media/" + path
}
