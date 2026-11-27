package objstore

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

// S3 is a minimal S3 client (path-style URLs, AWS Signature V4) with just
// the calls the shop makes. It needs no SDK, and works against Garage.
type S3 struct {
	endpoint  *url.URL
	region    string
	bucket    string
	accessKey string
	secretKey string
	client    *http.Client
	now       func() time.Time
}

func NewS3(endpoint, region, bucket, accessKey, secretKey string) (*S3, error) {
	u, err := url.Parse(strings.TrimRight(endpoint, "/"))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("bad S3 endpoint %q", endpoint)
	}
	return &S3{
		endpoint: u, region: region, bucket: bucket, accessKey: accessKey, secretKey: secretKey,
		// No overall timeout: large videos stream through Serve. Callers pass
		// contexts with deadlines instead.
		client: &http.Client{Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			MaxIdleConnsPerHost:   16,
			IdleConnTimeout:       90 * time.Second,
			ResponseHeaderTimeout: 60 * time.Second,
		}},
		now: time.Now,
	}, nil
}

const emptySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func (s *S3) objectURL(key string) string {
	return s.endpoint.String() + "/" + s.bucket + "/" + key
}

// newRequest builds a signed request. payloadHash is the hex SHA-256 of the
// body; extra headers whose names start with x-amz- are signed too.
func (s *S3) newRequest(ctx context.Context, method, key string, body io.Reader, size int64, payloadHash string, extra map[string]string) (*http.Request, error) {
	if !ValidKey(key) {
		return nil, fmt.Errorf("invalid key %q", key)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.objectURL(key), body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.ContentLength = size
	}
	for k, v := range extra {
		req.Header.Set(k, v)
	}
	s.sign(req, payloadHash)
	return req, nil
}

func (s *S3) sign(req *http.Request, payloadHash string) {
	t := s.now().UTC()
	amzDate := t.Format("20060102T150405Z")
	day := t.Format("20060102")
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)

	signed := map[string]string{"host": req.URL.Host}
	for k, v := range req.Header {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "x-amz-") {
			signed[lk] = strings.TrimSpace(strings.Join(v, ","))
		}
	}
	names := make([]string, 0, len(signed))
	for k := range signed {
		names = append(names, k)
	}
	sort.Strings(names)
	var canonHeaders strings.Builder
	for _, k := range names {
		canonHeaders.WriteString(k + ":" + signed[k] + "\n")
	}
	signedHeaders := strings.Join(names, ";")

	canonical := strings.Join([]string{
		req.Method,
		req.URL.EscapedPath(),
		req.URL.RawQuery,
		canonHeaders.String(),
		signedHeaders,
		payloadHash,
	}, "\n")
	scope := day + "/" + s.region + "/s3/aws4_request"
	toSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hexSHA256([]byte(canonical))

	key := hmacSHA256([]byte("AWS4"+s.secretKey), day)
	key = hmacSHA256(key, s.region)
	key = hmacSHA256(key, "s3")
	key = hmacSHA256(key, "aws4_request")
	sig := hex.EncodeToString(hmacSHA256(key, toSign))

	req.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		s.accessKey, scope, signedHeaders, sig))
}

func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

func hexSHA256(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func fileSHA256(f *os.File) (string, int64, error) {
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func s3Error(resp *http.Response, op, key string) error {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	return fmt.Errorf("s3 %s %s: %s: %s", op, key, resp.Status, strings.TrimSpace(string(b)))
}

func (s *S3) Put(ctx context.Context, key, path, contentType string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sum, size, err := fileSHA256(f)
	if err != nil {
		return err
	}
	req, err := s.newRequest(ctx, http.MethodPut, key, f, size, sum, nil)
	if err != nil {
		return err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return s3Error(resp, "put", key)
	}
	io.Copy(io.Discard, resp.Body) //nolint:errcheck
	return nil
}

func (s *S3) Copy(ctx context.Context, srcKey, dstKey string) error {
	if !ValidKey(srcKey) {
		return fmt.Errorf("invalid key %q", srcKey)
	}
	req, err := s.newRequest(ctx, http.MethodPut, dstKey, nil, 0, emptySHA256,
		map[string]string{"X-Amz-Copy-Source": "/" + s.bucket + "/" + srcKey})
	if err != nil {
		return err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	// S3 can answer 200 and still report an error in the body.
	if resp.StatusCode != http.StatusOK || strings.Contains(string(body), "<Error>") {
		return fmt.Errorf("s3 copy %s → %s: %s: %s", srcKey, dstKey, resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}

func (s *S3) Size(ctx context.Context, key string) (int64, error) {
	req, err := s.newRequest(ctx, http.MethodHead, key, nil, 0, emptySHA256, nil)
	if err != nil {
		return 0, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return resp.ContentLength, nil
	case http.StatusNotFound:
		return 0, ErrNotFound
	default:
		return 0, fmt.Errorf("s3 head %s: %s", key, resp.Status)
	}
}

func (s *S3) Delete(ctx context.Context, key string) error {
	req, err := s.newRequest(ctx, http.MethodDelete, key, nil, 0, emptySHA256, nil)
	if err != nil {
		return err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		return s3Error(resp, "delete", key)
	}
	return nil
}

// Serve proxies a GET to the bucket, passing Range and validators through
// so seeking in videos and browser caching work as with a file server.
func (s *S3) Serve(w http.ResponseWriter, r *http.Request, key string) {
	req, err := s.newRequest(r.Context(), r.Method, key, nil, 0, emptySHA256, nil)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	for _, h := range []string{"Range", "If-None-Match", "If-Modified-Since", "If-Range"} {
		if v := r.Header.Get(h); v != "" {
			req.Header.Set(h, v)
		}
	}
	resp, err := s.client.Do(req)
	if err != nil {
		if r.Context().Err() == nil {
			http.Error(w, "media temporarily unavailable", http.StatusBadGateway)
		}
		return
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK, http.StatusPartialContent, http.StatusNotModified, http.StatusRequestedRangeNotSatisfiable:
	case http.StatusNotFound, http.StatusForbidden:
		http.NotFound(w, r)
		return
	default:
		http.Error(w, "media temporarily unavailable", http.StatusBadGateway)
		return
	}
	for _, h := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "ETag", "Last-Modified"} {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	if w.Header().Get("Accept-Ranges") == "" {
		w.Header().Set("Accept-Ranges", "bytes")
	}
	w.WriteHeader(resp.StatusCode)
	if r.Method != http.MethodHead {
		io.Copy(w, resp.Body) //nolint:errcheck
	}
}
