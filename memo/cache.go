// Package memo remembers results by key and shares calls that are in flight.
package memo

import (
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

// store is a map that remembers the order of its keys, oldest first. Its owner guards it
// and calls init, which must not be followed by a copy.
type store[K comparable, E any] struct {
	entries map[K]*node[K, E]
	root    node[K, E] // of a ring: root.next is the oldest, root.prev the newest
}

type node[K comparable, E any] struct {
	prev, next *node[K, E]
	key        K
	entry      E
}

func (s *store[K, E]) init() {
	s.entries = map[K]*node[K, E]{}
	s.root.prev, s.root.next = &s.root, &s.root
}

func (s *store[K, E]) get(key K) (E, *node[K, E]) {
	n := s.entries[key]
	if n == nil {
		var none E
		return none, nil
	}
	return n.entry, n
}

// set adds key as the newest, or replaces its entry where it stands, and then drops the
// oldest if there are more than maxSize.
func (s *store[K, E]) set(key K, entry E, maxSize int) {
	if n := s.entries[key]; n != nil {
		n.key, n.entry = key, entry
		return
	}
	var n *node[K, E]
	if len(s.entries) >= maxSize && s.root.next != &s.root { // the node of the oldest serves the newest
		n = s.root.next
		delete(s.entries, n.key)
		n.unlink()
	} else {
		n = &node[K, E]{}
	}
	n.key, n.entry = key, entry
	s.entries[key] = n
	s.append(n)
}

func (n *node[K, E]) unlink() { n.prev.next, n.next.prev = n.next, n.prev }

// append puts n, which is not in the ring, after the newest.
func (s *store[K, E]) append(n *node[K, E]) {
	n.prev, n.next = s.root.prev, &s.root
	n.prev.next, s.root.prev = n, n
}

// touch makes n the newest.
func (s *store[K, E]) touch(n *node[K, E]) {
	if n != s.root.prev {
		n.unlink()
		s.append(n)
	}
}

func (s *store[K, E]) remove(key K) bool {
	n := s.entries[key]
	if n == nil {
		return false
	}
	n.unlink()
	delete(s.entries, key)
	return true
}

func (s *store[K, E]) clear() {
	clear(s.entries)
	s.root.prev, s.root.next = &s.root, &s.root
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
	c := &Cache[K, V]{maxSize: maxSize}
	c.store.init()
	return c, nil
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
