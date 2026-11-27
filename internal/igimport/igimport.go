// Package igimport loads an Instagram "Download your information" export
// (JSON format) into the shop: every post and reel becomes a draft product
// with its photos/videos attached, ready for a price and sizes in the admin.
//
// Running it twice is safe: posts already imported are skipped.
package igimport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/arshamalh/boutique-taraneh/internal/media"
	"github.com/arshamalh/boutique-taraneh/internal/store"
)

type Options struct {
	ExportDir string // unzipped export folder
	MediaDir  string
	DryRun    bool
}

type Result struct {
	Posts, Created, Skipped, Files int
}

type post struct {
	ref     string
	caption string
	taken   time.Time
	files   []string // absolute paths
}

func Run(ctx context.Context, st *store.Store, opt Options, log *slog.Logger) (Result, error) {
	var res Result
	posts, err := collect(opt.ExportDir)
	if err != nil {
		return res, err
	}
	res.Posts = len(posts)
	if len(posts) == 0 {
		return res, errors.New("no posts or reels found; point this at the unzipped Instagram export folder")
	}

	cats, err := st.ListCategories(ctx)
	if err != nil {
		return res, err
	}
	catIDs := map[string]int64{}
	for _, c := range cats {
		catIDs[c.Slug] = c.ID
	}

	for _, p := range posts {
		if _, err := st.ProductIDBySourceRef(ctx, p.ref); err == nil {
			res.Skipped++
			continue
		} else if !errors.Is(err, store.ErrNotFound) {
			return res, err
		}
		name := titleFrom(p.caption, p.taken)
		in := store.ProductInput{Name: name, Description: strings.TrimSpace(p.caption), Status: "draft"}
		if id, ok := catIDs[guessCategory(p.caption)]; ok {
			in.CategoryID = &id
		}
		if opt.DryRun {
			log.Info("would import", "name", name, "files", len(p.files), "date", p.taken.Format("2006-01-02"))
			res.Created++
			res.Files += len(p.files)
			continue
		}
		id, err := st.CreateProduct(ctx, in, p.ref)
		if err != nil {
			return res, fmt.Errorf("create %q: %w", name, err)
		}
		for _, f := range p.files {
			kind, ext, err := media.Kind(f)
			if err != nil {
				continue
			}
			src, err := os.Open(f)
			if err != nil {
				return res, err
			}
			rel, err := media.Save(opt.MediaDir, id, ext, src)
			src.Close()
			if err != nil {
				return res, err
			}
			if _, err := st.AddMedia(ctx, id, kind, rel, name); err != nil {
				return res, err
			}
			res.Files++
		}
		res.Created++
		log.Info("imported", "id", id, "name", name, "files", len(p.files))
	}
	return res, nil
}

// collect finds posts in posts_*.json / reels.json; if the export has no
// JSON (HTML format), it falls back to one product per media file.
func collect(root string) ([]post, error) {
	var jsonFiles []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if !d.IsDir() && strings.HasSuffix(name, ".json") &&
			(strings.HasPrefix(name, "posts_") || name == "reels.json" || name == "igtv_videos.json") {
			jsonFiles = append(jsonFiles, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	var posts []post
	for _, jf := range jsonFiles {
		raw, err := os.ReadFile(jf)
		if err != nil {
			return nil, err
		}
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("%s: %w", jf, err)
		}
		walkPosts(v, func(obj map[string]any) {
			p := toPost(root, obj)
			if len(p.files) == 0 || seen[p.ref] {
				return
			}
			seen[p.ref] = true
			posts = append(posts, p)
		})
	}

	if len(posts) == 0 { // HTML-format export or plain folder of files
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error { //nolint:errcheck
			if err != nil || d.IsDir() {
				return nil
			}
			if _, _, err := media.Kind(path); err != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			info, _ := d.Info()
			taken := time.Now()
			if info != nil {
				taken = info.ModTime()
			}
			posts = append(posts, post{ref: "ig-file:" + filepath.ToSlash(rel), taken: taken, files: []string{path}})
			return nil
		})
	}

	sort.Slice(posts, func(i, j int) bool { return posts[i].taken.Before(posts[j].taken) })
	return posts, nil
}

// walkPosts calls fn for every object that has a "media" list of {uri: …}.
func walkPosts(v any, fn func(map[string]any)) {
	switch t := v.(type) {
	case []any:
		for _, e := range t {
			walkPosts(e, fn)
		}
	case map[string]any:
		if ms, ok := t["media"].([]any); ok && len(ms) > 0 {
			if m0, ok := ms[0].(map[string]any); ok {
				if _, ok := m0["uri"].(string); ok {
					fn(t)
					return
				}
			}
		}
		for _, e := range t {
			walkPosts(e, fn)
		}
	}
}

func toPost(root string, obj map[string]any) post {
	var p post
	p.caption = fixMojibake(str(obj["title"]))
	if ts, ok := obj["creation_timestamp"].(float64); ok {
		p.taken = time.Unix(int64(ts), 0)
	}
	for _, m := range obj["media"].([]any) {
		mm, ok := m.(map[string]any)
		if !ok {
			continue
		}
		uri := str(mm["uri"])
		if p.ref == "" {
			p.ref = "ig:" + uri
		}
		if p.caption == "" {
			p.caption = fixMojibake(str(mm["title"]))
		}
		if p.taken.IsZero() {
			if ts, ok := mm["creation_timestamp"].(float64); ok {
				p.taken = time.Unix(int64(ts), 0)
			}
		}
		if f := resolve(root, uri); f != "" {
			p.files = append(p.files, f)
		}
	}
	return p
}

// resolve finds the file for an export uri such as "media/posts/202411/x.mp4";
// depending on the export version it sits at the root or one level down.
func resolve(root, uri string) string {
	if uri == "" || strings.Contains(uri, "://") {
		return ""
	}
	clean := filepath.Clean(filepath.FromSlash(uri))
	if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return ""
	}
	candidates := []string{filepath.Join(root, clean)}
	if entries, err := os.ReadDir(root); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				candidates = append(candidates, filepath.Join(root, e.Name(), clean))
			}
		}
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

func str(v any) string { s, _ := v.(string); return s }

// fixMojibake undoes Instagram's export bug where UTF-8 bytes are written
// as separate \u00XX characters (so Persian shows up as "Ø¨Ù...").
func fixMojibake(s string) string {
	b := make([]byte, 0, len(s))
	for _, r := range s {
		if r > 0xFF {
			return s // already proper Unicode
		}
		b = append(b, byte(r))
	}
	if utf8.Valid(b) {
		return string(b)
	}
	return s
}

var hashtags = regexp.MustCompile(`[#@][\p{L}\p{N}_\x{200c}]+`)

func titleFrom(caption string, taken time.Time) string {
	for _, line := range strings.Split(caption, "\n") {
		line = strings.TrimSpace(hashtags.ReplaceAllString(line, ""))
		line = strings.TrimFunc(line, func(r rune) bool { return !(isLetterOrDigit(r)) })
		if utf8.RuneCountInString(line) >= 3 {
			if r := []rune(line); len(r) > 60 {
				line = strings.TrimSpace(string(r[:60])) + "…"
			}
			return line
		}
	}
	if taken.IsZero() {
		return "محصول اینستاگرام"
	}
	return "محصول اینستاگرام " + taken.Format("2006-01-02")
}

func isLetterOrDigit(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
		(r >= 0x0600 && r <= 0x06FF) || (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF)
}

// guessCategory picks a starting category from Persian keywords in the caption.
func guessCategory(caption string) string {
	rules := []struct{ slug, words string }{
		{"scarves", "شال|روسری|اسکارف"},
		{"socks", "جوراب"},
		{"underwear", "لباس زیر|شورت|سوتین|لانژری"},
		{"kids", "بچگانه|کودک|دخترانه|پسرانه|نوزاد"},
		{"sleepwear", "راحتی|خواب|پیژامه|ست "},
		{"men", "مردانه"},
		{"women", "زنانه|مانتو|تونیک"},
	}
	for _, rule := range rules {
		for _, w := range strings.Split(rule.words, "|") {
			if strings.Contains(caption, w) {
				return rule.slug
			}
		}
	}
	return ""
}
