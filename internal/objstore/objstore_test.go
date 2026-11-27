package objstore

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestValidKey(t *testing.T) {
	for _, k := range []string{"products/12/ab12.mp4", "seed/never-stop-tee.jpg", "a"} {
		if !ValidKey(k) {
			t.Errorf("%q should be valid", k)
		}
	}
	for _, k := range []string{"", "/a", "a/../b", "../x", "a//b", "A.jpg", "a b", "a/", "ت.jpg"} {
		if ValidKey(k) {
			t.Errorf("%q should be invalid", k)
		}
	}
}

// testStore runs the same checks against any backend.
func testStore(t *testing.T, s Store) {
	ctx := context.Background()
	src := filepath.Join(t.TempDir(), "x.txt")
	if err := os.WriteFile(src, []byte("0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Size(ctx, "t/missing.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Size(missing) = %v, want ErrNotFound", err)
	}
	if err := s.Put(ctx, "t/a.txt", src, "text/plain"); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Size(ctx, "t/a.txt"); err != nil || n != 10 {
		t.Fatalf("Size = %d, %v", n, err)
	}
	if err := s.Copy(ctx, "t/a.txt", "t/b.txt"); err != nil {
		t.Fatal(err)
	}
	if err := s.Copy(ctx, "t/nope.txt", "t/c.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Copy(missing) = %v, want ErrNotFound", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Serve(w, r, r.URL.Path[1:])
	}))
	defer srv.Close()

	get := func(path, rng string) (*http.Response, string) {
		req, _ := http.NewRequest("GET", srv.URL+"/"+path, nil)
		if rng != "" {
			req.Header.Set("Range", rng)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp, string(b)
	}
	if resp, body := get("t/b.txt", ""); resp.StatusCode != 200 || body != "0123456789" {
		t.Fatalf("GET = %d %q", resp.StatusCode, body)
	}
	resp, body := get("t/b.txt", "bytes=2-4")
	if resp.StatusCode != 206 || body != "234" || resp.Header.Get("Content-Range") != "bytes 2-4/10" {
		t.Fatalf("Range GET = %d %q %q", resp.StatusCode, body, resp.Header.Get("Content-Range"))
	}
	if resp, _ := get("t/zzz.txt", ""); resp.StatusCode != 404 {
		t.Fatalf("missing GET = %d", resp.StatusCode)
	}

	for _, k := range []string{"t/a.txt", "t/b.txt", "t/already-gone.txt"} {
		if err := s.Delete(ctx, k); err != nil {
			t.Fatalf("Delete(%s) = %v", k, err)
		}
	}
	if _, err := s.Size(ctx, "t/a.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
}

func TestDisk(t *testing.T) { testStore(t, &Disk{Dir: t.TempDir()}) }

// TestS3 runs against a real S3 server when one is configured, e.g. a local
// Garage:  S3_TEST_ENDPOINT=http://127.0.0.1:3900 S3_TEST_BUCKET=… S3_TEST_KEY=… S3_TEST_SECRET=…
func TestS3(t *testing.T) {
	ep := os.Getenv("S3_TEST_ENDPOINT")
	if ep == "" {
		t.Skip("S3_TEST_ENDPOINT not set")
	}
	s, err := NewS3(ep, "garage", os.Getenv("S3_TEST_BUCKET"), os.Getenv("S3_TEST_KEY"), os.Getenv("S3_TEST_SECRET"))
	if err != nil {
		t.Fatal(err)
	}
	testStore(t, s)
}
