package shorten

import (
	"errors"
	"testing"
)

func TestShorten_ValidatesURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"plain https", "https://example.com/path?q=1", false},
		{"plain http", "http://example.com", false},
		{"trims whitespace", "  https://example.com  ", false},
		{"empty", "", true},
		{"relative", "/foo/bar", true},
		{"missing scheme", "example.com", true},
		{"unsupported scheme", "ftp://example.com", true},
		{"scheme only", "https://", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(NewMemoryStore())
			link, err := svc.Shorten(tt.url)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidURL) {
					t.Fatalf("expected ErrInvalidURL, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if link.Code == "" {
				t.Fatal("expected a non-empty code")
			}
		})
	}
}

func TestShorten_RetriesOnCollision(t *testing.T) {
	// A generator that returns the same code twice then a unique one forces the
	// service down its collision-retry path.
	codes := []string{"dup", "dup", "unique"}
	i := 0
	gen := func() string {
		c := codes[i]
		i++
		return c
	}

	store := NewMemoryStore()
	svc := NewService(store, WithCodeGenerator(gen))

	first, err := svc.Shorten("https://a.example")
	if err != nil || first.Code != "dup" {
		t.Fatalf("first shorten: code=%q err=%v", first.Code, err)
	}

	second, err := svc.Shorten("https://b.example")
	if err != nil {
		t.Fatalf("second shorten should have retried past the collision: %v", err)
	}
	if second.Code != "unique" {
		t.Fatalf("expected retried code %q, got %q", "unique", second.Code)
	}
}

func TestResolve_IncrementsVisitsAndErrors(t *testing.T) {
	store := NewMemoryStore()
	svc := NewService(store, WithCodeGenerator(func() string { return "abc123" }))

	if _, err := svc.Shorten("https://example.com"); err != nil {
		t.Fatalf("setup shorten failed: %v", err)
	}

	for n := 1; n <= 3; n++ {
		got, err := svc.Resolve("abc123")
		if err != nil {
			t.Fatalf("resolve %d: %v", n, err)
		}
		if got != "https://example.com" {
			t.Fatalf("resolve returned %q", got)
		}
	}

	stats, err := svc.Stats("abc123")
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats.Visits != 3 {
		t.Fatalf("expected 3 visits, got %d", stats.Visits)
	}

	if _, err := svc.Resolve("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestListAndDelete(t *testing.T) {
	store := NewMemoryStore()
	n := 0
	svc := NewService(store, WithCodeGenerator(func() string {
		n++
		return string(rune('a'+n-1)) + "code"
	}))

	for _, u := range []string{"https://1.example", "https://2.example", "https://3.example"} {
		if _, err := svc.Shorten(u); err != nil {
			t.Fatalf("shorten %s: %v", u, err)
		}
	}

	links, err := svc.List(20, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(links) != 3 {
		t.Fatalf("expected 3 links, got %d", len(links))
	}
	// newest first
	if links[0].URL != "https://3.example" {
		t.Fatalf("expected newest first, got %q", links[0].URL)
	}

	if err := svc.Delete(links[0].Code); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := svc.Stats(links[0].Code); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected deleted link to be gone, got %v", err)
	}
}
