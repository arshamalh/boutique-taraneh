// Package seed loads the starter catalogue: seed/products.json (in git and
// in the image) plus the photos and reel it names. The media files are kept
// out of git; `boutique seed-upload` puts them in the bucket under seed/,
// and `boutique seed` copies them from there (or reads seed/media/ directly
// when the files are on this machine, as in local development).
//
// Products come in active with no price ("coming soon") and no stock, so
// nothing can be ordered until the price and stock are set in the admin.
// Re-running skips products already there.
package seed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/arshamalh/boutique-taraneh/internal/media"
	"github.com/arshamalh/boutique-taraneh/internal/objstore"
	"github.com/arshamalh/boutique-taraneh/internal/store"
)

type item struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Featured    bool     `json:"featured"`
	Colors      []string `json:"colors"`
	Sizes       []string `json:"sizes"`
	Media       []string `json:"media"`
}

func load(dir string) ([]item, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "products.json"))
	if err != nil {
		return nil, err
	}
	var items []item
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("products.json: %w", err)
	}
	return items, nil
}

// SeedKey is where a seed file lives in the bucket.
func SeedKey(name string) string { return "seed/" + strings.ToLower(name) }

// Upload puts seed/media/* into the store under seed/, skipping files that
// are already there with the same size.
func Upload(ctx context.Context, objects objstore.Store, dir string, log *slog.Logger) (int, error) {
	items, err := load(dir)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, it := range items {
		for _, name := range it.Media {
			_, ext, err := media.Kind(name)
			if err != nil {
				return n, fmt.Errorf("%s: %w", name, err)
			}
			path := filepath.Join(dir, "media", name)
			st, err := os.Stat(path)
			if err != nil {
				return n, err
			}
			key := SeedKey(name)
			if size, err := objects.Size(ctx, key); err == nil && size == st.Size() {
				continue
			} else if err != nil && !errors.Is(err, objstore.ErrNotFound) {
				return n, err
			}
			if err := objects.Put(ctx, key, path, media.ContentType(ext)); err != nil {
				return n, err
			}
			log.Info("uploaded", "key", key, "bytes", st.Size())
			n++
		}
	}
	return n, nil
}

func Run(ctx context.Context, st *store.Store, objects objstore.Store, dir string, log *slog.Logger) (created int, err error) {
	items, err := load(dir)
	if err != nil {
		return 0, err
	}
	cats, err := st.ListCategories(ctx)
	if err != nil {
		return 0, err
	}
	catID := map[string]int64{}
	for _, c := range cats {
		catID[c.Slug] = c.ID
	}

	// Insert in reverse so the first entry in the file is the newest product
	// (listed first on the home page).
	for i := len(items) - 1; i >= 0; i-- {
		it := items[i]
		ref := "seed:" + it.Key
		if _, err := st.ProductIDBySourceRef(ctx, ref); err == nil {
			continue
		} else if !errors.Is(err, store.ErrNotFound) {
			return created, err
		}

		in := store.ProductInput{Name: it.Name, Description: it.Description, Status: "active", Featured: it.Featured}
		if id, ok := catID[it.Category]; ok {
			in.CategoryID = &id
		}
		sizes, colors := it.Sizes, it.Colors
		if len(sizes) == 0 {
			sizes = []string{""}
		}
		if len(colors) == 0 {
			colors = []string{""}
		}
		for _, s := range sizes {
			for _, c := range colors {
				in.Variants = append(in.Variants, store.Variant{Size: s, Color: c})
			}
		}

		id, err := st.CreateProduct(ctx, in, ref)
		if err != nil {
			return created, fmt.Errorf("%s: %w", it.Key, err)
		}
		for j, name := range it.Media {
			kind, ext, err := media.Kind(name)
			if err != nil {
				return created, fmt.Errorf("%s: %w", name, err)
			}
			key := fmt.Sprintf("products/%d/seed-%d%s", id, j, ext)
			local := filepath.Join(dir, "media", name)
			if _, statErr := os.Stat(local); statErr == nil {
				err = objects.Put(ctx, key, local, media.ContentType(ext))
			} else {
				err = objects.Copy(ctx, SeedKey(name), key)
				if errors.Is(err, objstore.ErrNotFound) {
					err = fmt.Errorf("%s is neither in %s nor in the bucket; run `make seed-upload` first", name, filepath.Join(dir, "media"))
				}
			}
			if err != nil {
				st.DeleteProduct(ctx, id) //nolint:errcheck // leave no half-seeded product behind
				return created, err
			}
			if _, err := st.AddMedia(ctx, id, kind, key, "", it.Name); err != nil {
				return created, err
			}
		}
		created++
		log.Info("seeded", "product", it.Name)
	}
	return created, nil
}
