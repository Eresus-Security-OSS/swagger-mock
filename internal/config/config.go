package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

type Config struct {
	Version int                   `json:"version"`
	Cache   map[string]CacheEntry `json:"cache"`
	Routes  []Route               `json:"routes"`
}

type CacheEntry struct {
	Value json.RawMessage `json:"value"`
	TTL   string          `json:"ttl,omitempty"`
}

type Route struct {
	Method   string          `json:"method"`
	Path     string          `json:"path"`
	Status   int             `json:"status,omitempty"`
	Response json.RawMessage `json:"response"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	var cfg Config
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config %q: %w", path, err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return Config{}, fmt.Errorf("decode config %q: expected one JSON value", path)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config %q: %w", path, err)
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Version != 1 {
		return fmt.Errorf("unsupported or missing version %d (supported: 1)", c.Version)
	}
	for key, entry := range c.Cache {
		if strings.TrimSpace(key) == "" {
			return fmt.Errorf("cache keys must not be empty")
		}
		if len(entry.Value) == 0 {
			return fmt.Errorf("cache entry %q is missing value", key)
		}
		if entry.TTL != "" {
			if d, err := time.ParseDuration(entry.TTL); err != nil || d <= 0 {
				return fmt.Errorf("cache entry %q has invalid ttl %q (expected a positive duration)", key, entry.TTL)
			}
		}
	}
	for i, route := range c.Routes {
		if route.Method == "" || route.Path == "" || len(route.Response) == 0 {
			return fmt.Errorf("route %d requires method, path, and response", i)
		}
		if !strings.HasPrefix(route.Path, "/") {
			return fmt.Errorf("route %d path must begin with /", i)
		}
		if route.Status != 0 && (route.Status < 200 || route.Status > 599) {
			return fmt.Errorf("route %d has invalid status %d", i, route.Status)
		}
		for j := 0; j < i; j++ {
			if strings.EqualFold(route.Method, c.Routes[j].Method) && route.Path == c.Routes[j].Path {
				return fmt.Errorf("duplicate route %s %s", route.Method, route.Path)
			}
		}
	}
	return nil
}
