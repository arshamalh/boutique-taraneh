// Package media stores product photos and videos on disk (a k8s volume in
// production) under MEDIA_DIR/products/<product-id>/.
package media

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var ErrUnsupported = errors.New("فرمت فایل پشتیبانی نمی‌شود (jpg, png, webp, mp4, mov, webm)")

var kinds = map[string]string{
	".jpg": "image", ".jpeg": "image", ".png": "image", ".webp": "image", ".heic": "image",
	".mp4": "video", ".mov": "video", ".webm": "video", ".m4v": "video",
}

// Kind returns "image" or "video" for a file name, or ErrUnsupported.
func Kind(name string) (string, string, error) {
	ext := strings.ToLower(filepath.Ext(name))
	if ext == ".jpeg" {
		ext = ".jpg"
	}
	k, ok := kinds[ext]
	if !ok {
		return "", "", ErrUnsupported
	}
	return k, ext, nil
}

// Save copies src into the product's folder and returns the path relative
// to dir (what goes in the media table).
func Save(dir string, productID int64, ext string, src io.Reader) (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	rel := filepath.ToSlash(filepath.Join("products", fmt.Sprint(productID), hex.EncodeToString(b)+ext))
	full := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(full, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, src); err != nil {
		f.Close()
		os.Remove(full)
		return "", err
	}
	return rel, f.Close()
}

// Remove deletes a stored file; rel must stay inside dir.
func Remove(dir, rel string) error {
	clean := filepath.Clean(filepath.FromSlash(rel))
	if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
		return errors.New("bad media path")
	}
	err := os.Remove(filepath.Join(dir, clean))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
