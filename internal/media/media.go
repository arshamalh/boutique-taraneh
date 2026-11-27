// Package media turns an uploaded photo or video into what the shop serves:
// videos become a 720p H.264 MP4 (small enough for Iranian mobile data) plus
// a poster frame, large photos are scaled down to 1600 px. It uses ffmpeg
// when it's installed and keeps the original file when it isn't.
package media

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/arshamalh/boutique-taraneh/internal/objstore"
)

var ErrUnsupported = errors.New("فرمت فایل پشتیبانی نمی‌شود (jpg, png, webp, heic, mp4, mov, webm)")

var kinds = map[string]string{
	".jpg": "image", ".jpeg": "image", ".png": "image", ".webp": "image", ".heic": "image",
	".mp4": "video", ".mov": "video", ".webm": "video", ".m4v": "video",
}

var contentTypes = map[string]string{
	".jpg": "image/jpeg", ".png": "image/png", ".webp": "image/webp", ".heic": "image/heic",
	".mp4": "video/mp4", ".mov": "video/quicktime", ".webm": "video/webm", ".m4v": "video/mp4",
}

// Kind returns "image" or "video" and the normalized extension.
func Kind(name string) (kind, ext string, err error) {
	ext = strings.ToLower(filepath.Ext(name))
	if ext == ".jpeg" {
		ext = ".jpg"
	}
	k, ok := kinds[ext]
	if !ok {
		return "", "", ErrUnsupported
	}
	return k, ext, nil
}

func ContentType(ext string) string { return contentTypes[ext] }

// Stored is the result of Ingest: object keys for the media row.
type Stored struct {
	Kind   string
	Key    string
	Poster string // video only; "" if no frame could be taken
}

// Processor converts and uploads media. One conversion runs at a time: the
// server is small, and an x264 encode uses a whole core.
type Processor struct {
	Store  objstore.Store
	Log    *slog.Logger
	ffmpeg string
	mu     sync.Mutex
	once   sync.Once
}

func NewProcessor(store objstore.Store, log *slog.Logger) *Processor {
	p := &Processor{Store: store, Log: log}
	p.ffmpeg, _ = exec.LookPath("ffmpeg")
	return p
}

func (p *Processor) warnNoFFmpeg() {
	p.once.Do(func() {
		p.Log.Warn("ffmpeg not found: media is stored as uploaded (no compression, no video posters)")
	})
}

// Ingest processes the file at src (named name by the user) and stores it
// under products/<productID>/. src is left in place for the caller to remove.
func (p *Processor) Ingest(ctx context.Context, productID int64, name, src string) (Stored, error) {
	kind, ext, err := Kind(name)
	if err != nil {
		return Stored{}, err
	}
	work, err := os.MkdirTemp("", "media-*")
	if err != nil {
		return Stored{}, err
	}
	defer os.RemoveAll(work)

	out, outExt, poster := src, ext, ""
	if p.ffmpeg == "" {
		p.warnNoFFmpeg()
	} else {
		p.mu.Lock()
		switch kind {
		case "video":
			out, outExt, poster = p.video(ctx, src, work)
		case "image":
			out, outExt = p.image(ctx, src, ext, work)
		}
		p.mu.Unlock()
	}

	base := fmt.Sprintf("products/%d/%s", productID, randomName())
	st := Stored{Kind: kind, Key: base + outExt}
	if err := p.Store.Put(ctx, st.Key, out, ContentType(outExt)); err != nil {
		return Stored{}, err
	}
	if poster != "" {
		st.Poster = base + ".poster.jpg"
		if err := p.Store.Put(ctx, st.Poster, poster, "image/jpeg"); err != nil {
			p.Log.Warn("storing poster failed", "key", st.Poster, "err", err)
			st.Poster = ""
		}
	}
	return st, nil
}

// video re-encodes to H.264/AAC MP4 with the short side at most 720 px, at
// most 30 fps, and moov at the front so playback starts before the download
// ends. It falls back to the original on failure.
func (p *Processor) video(ctx context.Context, src, work string) (out, ext, poster string) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	out = filepath.Join(work, "video.mp4")
	err := p.run(ctx, "-i", src, "-map", "0:v:0", "-map", "0:a:0?",
		"-vf", "scale='if(gt(iw,ih),-2,min(720,iw))':'if(gt(iw,ih),min(720,ih),-2)'",
		"-fpsmax", "30", "-c:v", "libx264", "-preset", "veryfast", "-crf", "26", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "96k", "-movflags", "+faststart", out)
	if err != nil {
		p.Log.Warn("video conversion failed; storing the original", "err", err)
		_, ext, _ := Kind(src)
		return src, ext, ""
	}
	poster = filepath.Join(work, "poster.jpg")
	if err := p.run(ctx, "-ss", "1", "-i", out, "-frames:v", "1", "-q:v", "4", poster); err != nil || !nonEmpty(poster) {
		if err := p.run(ctx, "-i", out, "-frames:v", "1", "-q:v", "4", poster); err != nil || !nonEmpty(poster) {
			poster = ""
		}
	}
	return out, ".mp4", poster
}

// image scales photos larger than 1600 px down to a JPEG. It keeps the
// original when it's small already, when the result isn't smaller, and for
// JPEGs whose EXIF says to rotate them (ffmpeg would drop the rotation).
func (p *Processor) image(ctx context.Context, src, ext, work string) (string, string) {
	st, err := os.Stat(src)
	if err != nil || st.Size() < 400<<10 && ext != ".heic" {
		return src, ext
	}
	if ext == ".jpg" && exifRotated(src) {
		return src, ext
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	out := filepath.Join(work, "image.jpg")
	err = p.run(ctx, "-i", src, "-vf",
		"scale='min(1600,iw)':'min(1600,ih)':force_original_aspect_ratio=decrease", "-q:v", "3", out)
	if err != nil {
		p.Log.Warn("image conversion failed; storing the original", "err", err)
		return src, ext
	}
	if o, err := os.Stat(out); err != nil || (o.Size() >= st.Size() && ext != ".heic") {
		return src, ext
	}
	return out, ".jpg"
}

func (p *Processor) run(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, p.ffmpeg, append([]string{"-hide_banner", "-loglevel", "error", "-y"}, args...)...)
	outb, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(outb))
		if len(msg) > 300 {
			msg = msg[len(msg)-300:]
		}
		return fmt.Errorf("%w: %s", err, msg)
	}
	return nil
}

func nonEmpty(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Size() > 0
}

func randomName() string {
	b := make([]byte, 8)
	rand.Read(b) //nolint:errcheck
	return hex.EncodeToString(b)
}

// SaveTemp copies r into a temp file and returns its path.
func SaveTemp(r io.Reader, ext string) (string, error) {
	f, err := os.CreateTemp("", "upload-*"+ext)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), f.Close()
}
