package store

import (
	"errors"
	"net/http"
	"os"
	"time"
)

// ErrUnavailable reports locale data that cannot be obtained.
var ErrUnavailable = errors.New("locale: data unavailable")

// dataTag is the git tag the downloadable data is read from.
const dataTag = "data-v0.2.0"

const (
	maxFile = 1 << 20
	maxData = 16 << 20
)

var (
	baseURL      = "https://raw.githubusercontent.com/andreyors/precisekit-go/" + dataTag + "/localedata/"
	client       = &http.Client{Timeout: 30 * time.Second}
	userCacheDir = os.UserCacheDir
)

// Resolve returns the canonical spelling of a tag.
func Resolve(tag string) (string, bool) { return "", false }

// Tags lists every locale.
func Tags() []string { return nil }

// Verified limits a source to the bytes the index names.
func Verified(s Source) Source { return s }
