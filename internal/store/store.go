// Package store keeps bookmarks in memory.
package store

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

//go:generate go run golang.org/x/tools/cmd/stringer@v0.54.0 -type=Visibility -linecomment

// Visibility says who may see a bookmark.
type Visibility int

const (
	Private Visibility = iota // private
	Public                    // public
)

// MarshalText encodes v as "private" or "public".
func (v Visibility) MarshalText() ([]byte, error) { return []byte(v.String()), nil }

// UnmarshalText decodes "private" or "public".
func (v *Visibility) UnmarshalText(b []byte) error {
	switch strings.ToLower(string(b)) {
	case "private", "":
		*v = Private
	case "public":
		*v = Public
	default:
		return fmt.Errorf("unknown visibility %q", b)
	}
	return nil
}

// Bookmark is a saved link.
type Bookmark struct {
	ID         int64      `json:"id"`
	URL        string     `json:"url"`
	Title      string     `json:"title"`
	Tags       []string   `json:"tags,omitempty"`
	Visibility Visibility `json:"visibility"`
	Created    time.Time  `json:"created"`
}

var (
	ErrNotFound  = errors.New("bookmark not found")
	ErrDuplicate = errors.New("a bookmark for this URL already exists")
)

// Store is a concurrency-safe in-memory bookmark store.
type Store struct {
	mu    sync.RWMutex
	next  int64
	items map[int64]Bookmark
	byURL map[string]int64
	now   func() time.Time
}

// New returns an empty store.
func New() *Store {
	return &Store{items: map[int64]Bookmark{}, byURL: map[string]int64{}, now: time.Now}
}

// Create saves b with a new ID. URLs must be unique.
func (s *Store) Create(b Bookmark) (Bookmark, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.byURL[b.URL]; ok {
		return Bookmark{}, ErrDuplicate
	}
	s.next++
	b.ID = s.next
	b.Created = s.now().UTC()
	s.items[b.ID] = b
	s.byURL[b.URL] = b.ID
	return b, nil
}

// Get returns the bookmark with the given ID.
func (s *Store) Get(id int64) (Bookmark, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.items[id]
	if !ok {
		return Bookmark{}, ErrNotFound
	}
	return b, nil
}

// List returns all bookmarks, or those carrying tag, ordered by ID.
func (s *Store) List(tag string) []Bookmark {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Bookmark, 0, len(s.items))
	for _, b := range s.items {
		if tag == "" || slices.Contains(b.Tags, tag) {
			out = append(out, b)
		}
	}
	slices.SortFunc(out, func(a, b Bookmark) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// Delete removes the bookmark with the given ID.
func (s *Store) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.items[id]
	if !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	delete(s.byURL, b.URL)
	return nil
}
