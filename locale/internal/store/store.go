// Package store finds, checks and decodes locale data.
package store

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"embed"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/data"
)

//go:embed embedded
var embedded embed.FS

// entry is one locale of the index.
type entry struct{ tag, file string }

// Source returns the bytes of a data file, such as "fr.json.gz".
type Source func(ctx context.Context, name string) ([]byte, error)

// flight is the reading of one file, shared by everyone who asks for it meanwhile.
type flight struct {
	done      chan struct{} // closed when data or err is set
	data      *data.Locale
	err       error
	abandoned bool // the context of the reading caller ended it
}

// state is what has been read from one source.
type state struct {
	source Source
	files  map[string]*flight // being read, or read; failures are removed
	tags   sync.Map           // canonical tag to *data.Locale, read without mu
}

var (
	mu      sync.Mutex // guards the files of every state
	current atomic.Pointer[state]
)

func init() { SetSource(nil) }

// SetSource sets where data that is not built in comes from, nil meaning the download from
// this module's repository, and forgets the data read so far.
func SetSource(s Source) {
	current.Store(&state{source: s, files: map[string]*flight{}})
}

// compareFold compares tags ignoring the case of ASCII letters only: Unicode folding would
// also take U+017F for "s".
func compareFold(a, b string) int {
	lower := func(c byte) byte {
		if c >= 'A' && c <= 'Z' {
			return c + 'a' - 'A'
		}
		return c
	}
	for i := range min(len(a), len(b)) {
		if c := cmp.Compare(lower(a[i]), lower(b[i])); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a), len(b))
}

func find(tag string) (entry, bool) {
	i, ok := slices.BinarySearchFunc(index, tag, func(e entry, t string) int { return compareFold(e.tag, t) })
	if !ok {
		return entry{}, false
	}
	return index[i], true
}

// Resolve returns the canonical spelling of a tag, in any letter case.
func Resolve(tag string) (string, bool) {
	e, ok := find(tag)
	return e.tag, ok
}

// Tags lists every locale.
func Tags() []string {
	tags := make([]string, len(index))
	for i, e := range index {
		tags[i] = e.tag
	}
	return tags
}

// Loaded reports whether Get has the data of a tag, in its canonical spelling, in memory.
func Loaded(tag string) bool {
	_, ok := current.Load().tags.Load(tag)
	return ok
}

// Get returns the data of a tag, reading it on first use. The data is shared: do not change it.
func Get(ctx context.Context, tag string) (*data.Locale, error) {
	s := current.Load()
	// Data in use, asked for in its canonical spelling, is found without a search or a lock.
	if l, ok := s.tags.Load(tag); ok {
		return l.(*data.Locale), nil
	}
	e, ok := find(tag)
	if !ok {
		return nil, fmt.Errorf("locale: unsupported locale %.40q: %w", tag, errs.ErrInvalidArgValue)
	}
	mu.Lock()
	for {
		if l, ok := s.tags.Load(e.tag); ok {
			mu.Unlock()
			return l.(*data.Locale), nil
		}
		f := s.files[e.file]
		if f == nil {
			break
		}
		mu.Unlock()
		select {
		case <-f.done:
		case <-ctx.Done():
			return nil, failed(e.tag, ctx.Err())
		}
		if f.err == nil {
			return s.keep(e.tag, f.data), nil
		}
		if !f.abandoned {
			return nil, failed(e.tag, f.err)
		}
		mu.Lock()
	}
	// The error stands if the source panics or ends its goroutine.
	f := &flight{done: make(chan struct{}), err: errs.ErrNoResult}
	s.files[e.file] = f
	mu.Unlock()
	defer func() {
		if f.err != nil {
			mu.Lock()
			delete(s.files, e.file)
			mu.Unlock()
		}
		close(f.done)
	}()
	f.data, f.err = read(ctx, s.source, e.file)
	if f.err != nil {
		f.abandoned = ctx.Err() != nil
		return nil, failed(e.tag, f.err)
	}
	return s.keep(e.tag, f.data), nil
}

// keep stores the data of a file under one of its tags.
func (s *state) keep(tag string, file *data.Locale) *data.Locale {
	l := *file
	l.Tag = tag
	kept, _ := s.tags.LoadOrStore(tag, &l)
	return kept.(*data.Locale)
}

func failed(tag string, cause error) error {
	return fmt.Errorf("locale: data of %q: %w: %w", tag, ErrUnavailable, cause)
}

// read returns the decoded data of a file, built in or from the source.
func read(ctx context.Context, source Source, name string) (*data.Locale, error) {
	raw, err := embedded.ReadFile("embedded/" + name)
	if err != nil {
		if source == nil {
			source = download
		}
		if raw, err = source(ctx, name); err != nil {
			return nil, err
		}
	}
	if len(raw) > maxFile {
		return nil, fmt.Errorf("%s: larger than %d bytes", name, maxFile)
	}
	r, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	text, err := inflate(r, raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	l, err := data.Decode(text)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return l, nil
}

// inflate reads what r decompresses from raw into one buffer of the size the gzip trailer
// states, which is only a hint: the limit of the data holds whatever it says.
func inflate(r io.Reader, raw []byte) ([]byte, error) {
	size := 0
	if len(raw) >= 4 {
		size = int(min(binary.LittleEndian.Uint32(raw[len(raw)-4:]), maxData))
	}
	b := bytes.NewBuffer(make([]byte, 0, size+bytes.MinRead))
	if _, err := b.ReadFrom(io.LimitReader(r, maxData+1)); err != nil {
		return nil, err
	}
	if b.Len() > maxData {
		return nil, fmt.Errorf("larger than %d bytes", maxData)
	}
	return b.Bytes(), nil
}

// readAtMost reads all of r, refusing more than limit bytes.
func readAtMost(r io.Reader, limit int) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err == nil && len(b) > limit {
		err = fmt.Errorf("larger than %d bytes", limit)
	}
	return b, err
}
