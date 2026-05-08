package shorten

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ErrInvalidURL is returned when a URL cannot be shortened.
var ErrInvalidURL = errors.New("invalid url: must be an absolute http(s) URL")

// Service contains the URL-shortening business logic. It depends only on the
// Store interface and a code generator, both injectable for testing.
type Service struct {
	store   Store
	newCode func() string
	// maxAttempts bounds retries when a generated code collides.
	maxAttempts int
}

// Option configures a Service.
type Option func(*Service)

// WithCodeGenerator overrides the default random code generator.
func WithCodeGenerator(fn func() string) Option {
	return func(s *Service) { s.newCode = fn }
}

// NewService builds a Service with sensible defaults.
func NewService(store Store, opts ...Option) *Service {
	s := &Service{
		store:       store,
		newCode:     func() string { return GenerateCode(7) },
		maxAttempts: 5,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Shorten validates the URL and stores it under a freshly generated code,
// retrying on the (rare) event of a code collision.
func (s *Service) Shorten(rawURL string) (*Link, error) {
	normalized, err := normalizeURL(rawURL)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt < s.maxAttempts; attempt++ {
		link := &Link{Code: s.newCode(), URL: normalized}
		if err := s.store.Create(link); err != nil {
			lastErr = err
			continue // assume collision; try a new code
		}
		return link, nil
	}
	return nil, fmt.Errorf("could not allocate a unique code after %d attempts: %w", s.maxAttempts, lastErr)
}

// Resolve returns the target URL for a code and records a visit.
func (s *Service) Resolve(code string) (string, error) {
	link, err := s.store.GetByCode(code)
	if err != nil {
		return "", err
	}
	if err := s.store.IncrementVisits(code); err != nil {
		return "", err
	}
	return link.URL, nil
}

// Stats returns a link's metadata without recording a visit.
func (s *Service) Stats(code string) (*Link, error) {
	return s.store.GetByCode(code)
}

// List returns recent links, newest first (delegated to the store's ordering).
func (s *Service) List(limit, offset int) ([]Link, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.store.List(limit, offset)
}

// Delete removes a link by code.
func (s *Service) Delete(code string) error {
	return s.store.Delete(code)
}

func normalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrInvalidURL
	}
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", ErrInvalidURL
	}
	return u.String(), nil
}
