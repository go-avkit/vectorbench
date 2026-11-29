package bench

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// FetchPrefix downloads the header and the first n frames of the y4m file at
// url into dest and returns the SHA-256 of exactly those bytes. Only the prefix
// is requested (an HTTP Range request); a server that ignores Range sends the
// whole file, of which only the prefix is read and kept. The file is written
// under a temporary name and renamed once complete, so a cut download never
// leaves a prefix that looks whole.
func FetchPrefix(ctx context.Context, client *http.Client, url string, n int, dest string) (string, error) {
	head, err := get(ctx, client, url, 0, MaxHeaderLen-1)
	if err != nil {
		return "", err
	}
	hdr, err := io.ReadAll(io.LimitReader(head, MaxHeaderLen))
	head.Close()
	if err != nil {
		return "", err
	}
	y, err := ParseY4MHeader(hdr)
	if err != nil {
		return "", fmt.Errorf("%s: %w", url, err)
	}
	want, err := y.PrefixLen(n)
	if err != nil {
		return "", err
	}
	body, err := get(ctx, client, url, 0, want-1)
	if err != nil {
		return "", err
	}
	defer body.Close()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	got, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(body, want))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && got != want {
		err = fmt.Errorf("%s: got %d of %d bytes", url, got, want)
	}
	if err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// get requests bytes first..last. A 200 reply is accepted (the caller limits
// the read); anything but 200 and 206 is an error.
func get(ctx context.Context, client *http.Client, url string, first, last int64) (io.ReadCloser, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", first, last))
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		resp.Body.Close()
		return nil, fmt.Errorf("%s: HTTP %s", url, resp.Status)
	}
	return resp.Body, nil
}

// VerifyPin compares a computed SHA-256 with the pinned one.
func VerifyPin(name, got, pinned string) error {
	if pinned == "" {
		return fmt.Errorf("clip %s has no pinned SHA-256 (computed %s); run `vectorbench pin`, read what it fetched, and commit the result", name, got)
	}
	if got != pinned {
		return errors.New("clip " + name + ": SHA-256 mismatch: pinned " + pinned + ", got " + got)
	}
	return nil
}
