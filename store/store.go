// Package store
package store

import "sync"

type URLStore struct {
	visited sync.Map
}

// Visit => check if the url has already been visited
// this is done so as to aviod being stuck searching the same url again and again
func (s *URLStore) Visit(url string) bool {
	_, loaded := s.visited.LoadOrStore(url, true) // if key already exists loaded = true else loaded = false and new key is stored
	return loaded
}
