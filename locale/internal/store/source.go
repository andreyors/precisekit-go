package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// ErrUnavailable reports locale data that cannot be obtained.
var ErrUnavailable = errors.New("locale: data unavailable")

// dataTag is the git tag the downloadable data is read from. A pushed tag never moves: new
// data takes a new tag, and gen/pack.mjs a new index.
const dataTag = "data-v0.2.0"

// The most a data file may hold, compressed and decompressed.
const (
	maxFile = 1 << 20
	maxData = 16 << 20
)

// Variables so that tests can serve the data themselves.
var (
	baseURL      = "https://raw.githubusercontent.com/andreyors/precisekit-go/" + dataTag + "/localedata/"
	client       = &http.Client{Timeout: 30 * time.Second}
	userCacheDir = os.UserCacheDir
)

// Verified limits a source to the bytes the index names.
func Verified(s Source) Source {
	return func(ctx context.Context, name string) ([]byte, error) {
		raw, err := s(ctx, name)
		if err != nil {
			return nil, err
		}
		if err := verify(name, raw); err != nil {
			return nil, err
		}
		return raw, nil
	}
}

func verify(name string, raw []byte) error {
	if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != sums[name] {
		return fmt.Errorf("%s: SHA-256 mismatch", name)
	}
	return nil
}

// download is the default source: the user's cache, else the repository. The cache only
// saves time: a failure to read or write it is not an error.
func download(ctx context.Context, name string) ([]byte, error) {
	path := ""
	if dir, err := userCacheDir(); err == nil {
		path = filepath.Join(dir, "precisekit-go", dataTag, name)
		if raw, err := readCache(path); err == nil && verify(name, raw) == nil {
			return raw, nil
		}
	}
	raw, err := Verified(fetch)(ctx, name)
	if err == nil && path != "" {
		writeCache(path, raw)
	}
	return raw, err
}

func fetch(ctx context.Context, name string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+name, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", request.URL, response.Status)
	}
	raw, err := readAtMost(response.Body, maxFile)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", request.URL, err)
	}
	return raw, nil
}

func readCache(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readAtMost(f, maxFile)
}

// writeCache replaces a cache entry at once, so that no reader sees part of it.
func writeCache(path string, raw []byte) {
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	f, err := os.CreateTemp(dir, "*.tmp")
	if err != nil {
		return
	}
	_, err = f.Write(raw)
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
}
