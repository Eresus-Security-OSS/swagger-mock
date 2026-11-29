package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/eresus-security-oss/swagger-mock/internal/config"
)

type Server struct {
	routes []config.Route
	mu     sync.RWMutex
	cache  map[string]cacheValue
}

type cacheValue struct {
	value   json.RawMessage
	expires time.Time
}

func New(cfg config.Config) *Server {
	s := &Server{routes: cfg.Routes, cache: make(map[string]cacheValue, len(cfg.Cache))}
	now := time.Now()
	for key, entry := range cfg.Cache {
		item := cacheValue{value: append(json.RawMessage(nil), entry.Value...)}
		if entry.TTL != "" {
			d, _ := time.ParseDuration(entry.TTL) // Config validation guarantees this parses.
			item.expires = now.Add(d)
		}
		s.cache[key] = item
	}
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for _, route := range s.routes {
		if !strings.EqualFold(route.Method, r.Method) || !match(route.Path, r.URL.Path) {
			continue
		}
		var value any
		if err := json.Unmarshal(route.Response, &value); err != nil {
			http.Error(w, "invalid configured response", http.StatusInternalServerError)
			return
		}
		resolved, err := s.resolve(value, map[string]bool{})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		status := route.Status
		if status == 0 {
			status = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(resolved)
		return
	}
	http.NotFound(w, r)
}

func (s *Server) resolve(value any, visiting map[string]bool) (any, error) {
	switch current := value.(type) {
	case []any:
		result := make([]any, len(current))
		for i, item := range current {
			resolved, err := s.resolve(item, visiting)
			if err != nil {
				return nil, err
			}
			result[i] = resolved
		}
		return result, nil
	case map[string]any:
		if ref, ok := current["$ref"].(string); ok && len(current) == 1 {
			if visiting[ref] {
				return nil, fmt.Errorf("cache relationship cycle at %q", ref)
			}
			entry, ok := s.get(ref)
			if !ok {
				return nil, fmt.Errorf("cache relationship %q does not exist or has expired", ref)
			}
			var referenced any
			if err := json.Unmarshal(entry, &referenced); err != nil {
				return nil, fmt.Errorf("decode cache entry %q: %w", ref, err)
			}
			next := make(map[string]bool, len(visiting)+1)
			for key, active := range visiting {
				next[key] = active
			}
			next[ref] = true
			return s.resolve(referenced, next)
		}
		result := make(map[string]any, len(current))
		for key, item := range current {
			resolved, err := s.resolve(item, visiting)
			if err != nil {
				return nil, err
			}
			result[key] = resolved
		}
		return result, nil
	default:
		return value, nil
	}
}

func (s *Server) get(key string) (json.RawMessage, bool) {
	s.mu.RLock()
	item, ok := s.cache[key]
	if ok && !item.expires.IsZero() && time.Now().After(item.expires) {
		s.mu.RUnlock()
		s.mu.Lock()
		item, ok = s.cache[key]
		if ok && !item.expires.IsZero() && time.Now().After(item.expires) {
			delete(s.cache, key)
			ok = false
		}
		s.mu.Unlock()
		if !ok {
			return nil, false
		}
		return append(json.RawMessage(nil), item.value...), true
	}
	s.mu.RUnlock()
	if !ok {
		return nil, false
	}
	return append(json.RawMessage(nil), item.value...), true
}

func match(pattern, path string) bool {
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(path, "/"), "/")
	if pattern == "/" {
		return path == "/"
	}
	if len(patternParts) != len(pathParts) {
		return false
	}
	for i, part := range patternParts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") && len(part) > 2 {
			if pathParts[i] == "" {
				return false
			}
			continue
		}
		if part != pathParts[i] {
			return false
		}
	}
	return true
}
