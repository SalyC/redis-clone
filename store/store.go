package store

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

type item struct {
	Value     string    `json:"value"`
	ExpiresAt time.Time `json:"expiresAt,omitempty"`
}

type Store struct {
	mu   sync.RWMutex
	data map[string]item
}

func NewStore() *Store {
	return &Store{data: make(map[string]item)}
}

func (s *Store) Set(key, value string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}
	s.data[key] = item{Value: value, ExpiresAt: expiresAt}
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.data[key]
	if !ok {
		return "", false
	}
	if !it.ExpiresAt.IsZero() && time.Now().After(it.ExpiresAt) {
		delete(s.data, key)
		return "", false
	}
	return it.Value, true
}

func (s *Store) Expire(key string, ttl time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.data[key]
	if !ok {
		return false
	}
	it.ExpiresAt = time.Now().Add(ttl)
	s.data[key] = it
	return true
}

func (s *Store) TTL(key string) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.data[key]
	if !ok {
		return -2
	}
	if it.ExpiresAt.IsZero() {
		return -1
	}
	remaining := time.Until(it.ExpiresAt).Seconds()
	if remaining < 0 {
		return -2
	}
	return int64(remaining)
}

func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[key]; ok {
		delete(s.data, key)
		return true
	}
	return false
}

func (s *Store) CleanExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for key, it := range s.data {
		if !it.ExpiresAt.IsZero() && now.After(it.ExpiresAt) {
			delete(s.data, key)
		}
	}
}

func (s *Store) Save(filename string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return err
	}

	return nil
}

func (s *Store) Load(filename string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var loadedData map[string]item
	err = json.Unmarshal(data, &loadedData)
	if err != nil {
		return err
	}

	s.data = loadedData

	return nil
}
