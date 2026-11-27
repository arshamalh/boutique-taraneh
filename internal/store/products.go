package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"
)

// ---- categories -------------------------------------------------------------

func (s *Store) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, slug, name, sort_order FROM categories ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) SaveCategory(ctx context.Context, c Category) (Category, error) {
	var err error
	if c.ID == 0 {
		err = s.db.QueryRowContext(ctx,
			`INSERT INTO categories (slug, name, sort_order) VALUES ($1,$2,$3) RETURNING id`,
			c.Slug, c.Name, c.SortOrder).Scan(&c.ID)
	} else {
		var res sql.Result
		res, err = s.db.ExecContext(ctx,
			`UPDATE categories SET slug=$2, name=$3, sort_order=$4 WHERE id=$1`, c.ID, c.Slug, c.Name, c.SortOrder)
		if err == nil {
			if n, _ := res.RowsAffected(); n == 0 {
				return c, ErrNotFound
			}
		}
	}
	if isUniqueViolation(err) {
		return c, ErrConflict
	}
	return c, err
}

func (s *Store) DeleteCategory(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM categories WHERE id=$1`, id)
	return err
}

// ---- products: reading -------------------------------------------------------

type ProductFilter struct {
	CategorySlug string
	Query        string
	FeaturedOnly bool
	Statuses     []string // empty = active only
	Sort         string   // new | price_asc | price_desc
	Limit        int
	Offset       int
}

const productCols = `p.id, p.slug, p.name, p.description, p.category_id,
	COALESCE(c.slug,''), COALESCE(c.name,''), p.price, p.compare_at_price,
	p.status, p.featured, p.created_at, p.updated_at`

func scanProduct(row interface{ Scan(...any) error }, extra ...any) (*Product, error) {
	var p Product
	var catID, compare sql.NullInt64
	dest := append([]any{&p.ID, &p.Slug, &p.Name, &p.Description, &catID,
		&p.CategorySlug, &p.CategoryName, &p.Price, &compare,
		&p.Status, &p.Featured, &p.CreatedAt, &p.UpdatedAt}, extra...)
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if catID.Valid {
		p.CategoryID = &catID.Int64
	}
	if compare.Valid {
		p.CompareAtPrice = &compare.Int64
	}
	p.Media, p.Variants = []Media{}, []Variant{}
	return &p, nil
}

func (s *Store) ListProducts(ctx context.Context, f ProductFilter) ([]*Product, int, error) {
	if len(f.Statuses) == 0 {
		f.Statuses = []string{"active"}
	}
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 24
	}
	order := "p.created_at DESC, p.id DESC"
	switch f.Sort {
	case "price_asc":
		order = "p.price ASC, p.id DESC"
	case "price_desc":
		order = "p.price DESC, p.id DESC"
	}
	q := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(f.Query))

	rows, err := s.db.QueryContext(ctx, `
		SELECT `+productCols+`, count(*) OVER()
		FROM products p LEFT JOIN categories c ON c.id = p.category_id
		WHERE p.status = ANY($1)
		  AND ($2 = '' OR c.slug = $2)
		  AND ($3 = '' OR p.name ILIKE '%'||$3||'%' OR p.description ILIKE '%'||$3||'%')
		  AND (NOT $4 OR p.featured)
		ORDER BY `+order+`
		LIMIT $5 OFFSET $6`,
		pq.Array(f.Statuses), f.CategorySlug, q, f.FeaturedOnly, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var (
		out   = []*Product{}
		total int
	)
	for rows.Next() {
		p, err := scanProduct(rows, &total)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return out, total, s.attach(ctx, out)
}

// GetProduct finds a product by slug or numeric id. Hidden (draft/archived)
// products are returned only when includeHidden is true.
func (s *Store) GetProduct(ctx context.Context, slug string, id int64, includeHidden bool) (*Product, error) {
	p, err := scanProduct(s.db.QueryRowContext(ctx, `
		SELECT `+productCols+`
		FROM products p LEFT JOIN categories c ON c.id = p.category_id
		WHERE (p.slug = $1 OR p.id = $2) AND ($3 OR p.status = 'active')`, slug, id, includeHidden))
	if err != nil {
		return nil, err
	}
	return p, s.attach(ctx, []*Product{p})
}

// attach loads media and variants for a page of products in two queries.
func (s *Store) attach(ctx context.Context, ps []*Product) error {
	if len(ps) == 0 {
		return nil
	}
	ids := make([]int64, len(ps))
	byID := make(map[int64]*Product, len(ps))
	for i, p := range ps {
		ids[i] = p.ID
		byID[p.ID] = p
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, product_id, kind, path, poster_path, alt, sort_order FROM media
		WHERE product_id = ANY($1) ORDER BY product_id, sort_order, id`, pq.Array(ids))
	if err != nil {
		return err
	}
	for rows.Next() {
		var m Media
		var pid int64
		if err := rows.Scan(&m.ID, &pid, &m.Kind, &m.Path, &m.Poster, &m.Alt, &m.SortOrder); err != nil {
			rows.Close()
			return err
		}
		m.URL, m.PosterURL = mediaURL(m.Path), mediaURL(m.Poster)
		byID[pid].Media = append(byID[pid].Media, m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	rows, err = s.db.QueryContext(ctx, `
		SELECT id, product_id, size, color, stock FROM product_variants
		WHERE product_id = ANY($1) ORDER BY product_id, id`, pq.Array(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var v Variant
		var pid int64
		if err := rows.Scan(&v.ID, &pid, &v.Size, &v.Color, &v.Stock); err != nil {
			return err
		}
		p := byID[pid]
		p.Variants = append(p.Variants, v)
		if v.Stock > 0 {
			p.InStock = true
		}
	}
	return rows.Err()
}

// ---- products: writing -------------------------------------------------------

type ProductInput struct {
	Slug           string    `json:"slug"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	CategoryID     *int64    `json:"category_id"`
	Price          int64     `json:"price"`
	CompareAtPrice *int64    `json:"compare_at_price"`
	Status         string    `json:"status"`
	Featured       bool      `json:"featured"`
	Variants       []Variant `json:"variants"`
}

func (in *ProductInput) normalize() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || in.Price < 0 {
		return ErrInvalid
	}
	if in.CompareAtPrice != nil && *in.CompareAtPrice <= 0 {
		in.CompareAtPrice = nil
	}
	switch in.Status {
	case "draft", "active", "archived":
	case "":
		in.Status = "draft"
	default:
		return ErrInvalid
	}
	in.Slug = Slugify(in.Slug)
	if strings.TrimSpace(in.Slug) == "" || in.Slug == "product" {
		in.Slug = Slugify(in.Name)
	}
	seen := map[string]bool{}
	vs := in.Variants[:0]
	for _, v := range in.Variants {
		v.Size, v.Color = strings.TrimSpace(v.Size), strings.TrimSpace(v.Color)
		if v.Stock < 0 {
			v.Stock = 0
		}
		key := v.Size + "\x00" + v.Color
		if seen[key] {
			continue
		}
		seen[key] = true
		vs = append(vs, v)
	}
	in.Variants = vs
	if len(in.Variants) == 0 { // every product needs at least one sellable row
		in.Variants = []Variant{{Size: "فری‌سایز"}}
	}
	return nil
}

// freeSlug returns base, or base-2, base-3… whichever is unused (ignoring selfID).
func freeSlug(ctx context.Context, tx *sql.Tx, base string, selfID int64) (string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT slug FROM products WHERE (slug = $1 OR slug LIKE $2) AND id <> $3`,
		base, strings.NewReplacer(`%`, `\%`, `_`, `\_`).Replace(base)+"-%", selfID)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	taken := map[string]bool{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return "", err
		}
		taken[s] = true
	}
	if !taken[base] {
		return base, rows.Err()
	}
	for i := 2; ; i++ {
		if c := fmt.Sprintf("%s-%d", base, i); !taken[c] {
			return c, rows.Err()
		}
	}
}

func (s *Store) CreateProduct(ctx context.Context, in ProductInput, sourceRef string) (int64, error) {
	if err := in.normalize(); err != nil {
		return 0, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck

	slug, err := freeSlug(ctx, tx, in.Slug, 0)
	if err != nil {
		return 0, err
	}
	var ref any
	if sourceRef != "" {
		ref = sourceRef
	}
	var id int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO products (slug, name, description, category_id, price, compare_at_price, status, featured, source_ref)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
		slug, in.Name, in.Description, in.CategoryID, in.Price, in.CompareAtPrice, in.Status, in.Featured, ref).Scan(&id)
	if isUniqueViolation(err) {
		return 0, ErrConflict
	}
	if err != nil {
		return 0, err
	}
	if err := syncVariants(ctx, tx, id, in.Variants); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

func (s *Store) UpdateProduct(ctx context.Context, id int64, in ProductInput) error {
	if err := in.normalize(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	slug, err := freeSlug(ctx, tx, in.Slug, id)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE products SET slug=$2, name=$3, description=$4, category_id=$5, price=$6,
		       compare_at_price=$7, status=$8, featured=$9, updated_at=now()
		WHERE id=$1`,
		id, slug, in.Name, in.Description, in.CategoryID, in.Price, in.CompareAtPrice, in.Status, in.Featured)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := syncVariants(ctx, tx, id, in.Variants); err != nil {
		return err
	}
	return tx.Commit()
}

// syncVariants upserts the given (size, color) rows and removes the rest.
func syncVariants(ctx context.Context, tx *sql.Tx, productID int64, vs []Variant) error {
	keep := make([]int64, 0, len(vs))
	for _, v := range vs {
		var id int64
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO product_variants (product_id, size, color, stock) VALUES ($1,$2,$3,$4)
			ON CONFLICT (product_id, size, color) DO UPDATE SET stock = EXCLUDED.stock
			RETURNING id`, productID, v.Size, v.Color, v.Stock).Scan(&id); err != nil {
			return err
		}
		keep = append(keep, id)
	}
	_, err := tx.ExecContext(ctx,
		`DELETE FROM product_variants WHERE product_id=$1 AND NOT (id = ANY($2))`, productID, pq.Array(keep))
	return err
}

// DeleteProduct removes the product and returns its media object keys so
// the caller can delete the objects.
func (s *Store) DeleteProduct(ctx context.Context, id int64) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `DELETE FROM media WHERE product_id=$1 RETURNING path, poster_path`, id)
	if err != nil {
		return nil, err
	}
	var paths []string
	for rows.Next() {
		var p, poster string
		if err := rows.Scan(&p, &poster); err != nil {
			rows.Close()
			return nil, err
		}
		paths = append(paths, p)
		if poster != "" {
			paths = append(paths, poster)
		}
	}
	rows.Close()
	res, err := s.db.ExecContext(ctx, `DELETE FROM products WHERE id=$1`, id)
	if err != nil {
		return paths, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return paths, ErrNotFound
	}
	return paths, nil
}

// ---- media -------------------------------------------------------------------

func (s *Store) AddMedia(ctx context.Context, productID int64, kind, path, poster, alt string) (Media, error) {
	m := Media{Kind: kind, Path: path, URL: mediaURL(path), Poster: poster, PosterURL: mediaURL(poster), Alt: alt}
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO media (product_id, kind, path, poster_path, alt, sort_order)
		VALUES ($1,$2,$3,$4,$5, COALESCE((SELECT max(sort_order)+1 FROM media WHERE product_id=$1), 0))
		RETURNING id, sort_order`, productID, kind, path, poster, alt).Scan(&m.ID, &m.SortOrder)
	return m, err
}

func (s *Store) UpdateMedia(ctx context.Context, id int64, alt string, sortOrder int) error {
	res, err := s.db.ExecContext(ctx, `UPDATE media SET alt=$2, sort_order=$3 WHERE id=$1`, id, alt, sortOrder)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteMedia removes the row and returns the object keys to delete.
func (s *Store) DeleteMedia(ctx context.Context, id int64) ([]string, error) {
	var path, poster string
	err := s.db.QueryRowContext(ctx, `DELETE FROM media WHERE id=$1 RETURNING path, poster_path`, id).Scan(&path, &poster)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if poster != "" {
		return []string{path, poster}, nil
	}
	return []string{path}, nil
}

func (s *Store) ProductIDBySourceRef(ctx context.Context, ref string) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM products WHERE source_ref=$1`, ref).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return id, err
}
