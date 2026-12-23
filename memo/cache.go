// Package memo remembers results by key and shares calls that are in flight.
package memo

import (
	"container/list"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

// Unbounded and Forever switch off the limits of a cache.
const (
	Unbounded               = math.MaxInt
	Forever   time.Duration = math.MaxInt64
)

// store is a map that remembers the order of its keys, oldest first. Its owner guards it.
type store[K comparable, E any] struct {
	entries map[K]*list.Element
	order   list.List // of pair[K, E]
}

type pair[K comparable, E any] struct {
	key   K
	entry E
}

func newStore[K comparable, E any]() store[K, E] {
	return store[K, E]{entries: map[K]*list.Element{}}
}

func (s *store[K, E]) get(key K) (E, *list.Element) {
	element := s.entries[key]
	if element == nil {
		var none E
		return none, nil
	}
	return element.Value.(pair[K, E]).entry, element
}

// set adds key as the newest, or replaces its entry where it stands, and then drops the
// oldest if there are more than maxSize.
func (s *store[K, E]) set(key K, entry E, maxSize int) {
	if element := s.entries[key]; element != nil {
		element.Value = pair[K, E]{key, entry}
		return
	}
	s.entries[key] = s.order.PushBack(pair[K, E]{key, entry})
	if len(s.entries) > maxSize {
		s.remove(s.order.Front().Value.(pair[K, E]).key)
	}
}

func (s *store[K, E]) remove(key K) bool {
	element := s.entries[key]
	if element == nil {
		return false
	}
	s.order.Remove(element)
	delete(s.entries, key)
	return true
}

func (s *store[K, E]) clear() {
	clear(s.entries)
	s.order.Init()
}

func size(maxSize int) error {
	if maxSize < 1 {
		return fmt.Errorf("%w: maxSize must be positive, received %d", errs.ErrOutOfRange, maxSize)
	}
	return nil
}

// checkKey rejects a key that is not equal to itself, such as a NaN: a Go map can neither
// find nor delete it.
func checkKey[K comparable](key K) error {
	if key != key {
		return fmt.Errorf("%w: key %v is not equal to itself", errs.ErrInvalidArgValue, key)
	}
	return nil
}

// Cache remembers values by key and, when full, forgets the one added first. It is safe for
// concurrent use.
type Cache[K comparable, V any] struct {
	mu      sync.Mutex
	maxSize int
	store   store[K, V]
}

// NewCache returns a Cache of at most maxSize values; Unbounded for no limit.
func NewCache[K comparable, V any](maxSize int) (*Cache[K, V], error) {
	if err := size(maxSize); err != nil {
		return nil, err
	}
	return &Cache[K, V]{maxSize: maxSize, store: newStore[K, V]()}, nil
}

// Get returns the value of key, calling load for it if the cache has none. A failure is
// returned and not remembered. load runs without a lock, so it may use the Cache; callers
// that miss at the same time each call their load.
func (c *Cache[K, V]) Get(key K, load func() (V, error)) (V, error) {
	if err := checkKey(key); err != nil {
		var zero V
		return zero, err
	}
	c.mu.Lock()
	value, found := c.store.get(key)
	c.mu.Unlock()
	if found != nil {
		return value, nil
	}
	value, err := load()
	if err != nil {
		var zero V
		return zero, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store.set(key, value, c.maxSize)
	return value, nil
}

// Delete forgets key and reports whether it was there.
func (c *Cache[K, V]) Delete(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.store.remove(key)
}

// Len returns the number of values held.
func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.store.entries)
}

// Clear forgets everything.
func (c *Cache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store.clear()
}
