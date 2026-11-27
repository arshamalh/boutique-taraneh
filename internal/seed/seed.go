// Package seed loads the starter catalogue in seed/ (products.json plus the
// photos and reel the shop supplied). Products come in active with no price
// ("coming soon") and no stock, so nothing can be ordered until the price and
// stock are set in the admin. Re-running skips products already there.
package seed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/arshamalh/boutique-taraneh/internal/media"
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

func Run(ctx context.Context, st *store.Store, dir, mediaDir string, log *slog.Logger) (created int, err error) {
	raw, err := os.ReadFile(filepath.Join(dir, "products.json"))
	if err != nil {
		return 0, err
	}
	var items []item
	if err := json.Unmarshal(raw, &items); err != nil {
		return 0, fmt.Errorf("products.json: %w", err)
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
		for _, name := range it.Media {
			kind, ext, err := media.Kind(name)
			if err != nil {
				return created, fmt.Errorf("%s: %w", name, err)
			}
			f, err := os.Open(filepath.Join(dir, "media", name))
			if err != nil {
				return created, err
			}
			rel, err := media.Save(mediaDir, id, ext, f)
			f.Close()
			if err != nil {
				return created, err
			}
			if _, err := st.AddMedia(ctx, id, kind, rel, it.Name); err != nil {
				return created, err
			}
		}
		created++
		log.Info("seeded", "product", it.Name)
	}
	return created, nil
}
