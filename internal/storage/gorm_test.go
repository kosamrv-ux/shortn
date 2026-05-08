package storage

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/kosamrv-ux/shortn/internal/shorten"
)

// newStore spins up a GORM store backed by a throwaway SQLite file. The
// connection is closed on cleanup so Windows can remove the temp file.
func newStore(t *testing.T) *GormStore {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return NewGormStore(db)
}

func TestGormStore_CreateAndGet(t *testing.T) {
	store := newStore(t)
	link := &shorten.Link{Code: "abc123", URL: "https://example.com"}
	if err := store.Create(link); err != nil {
		t.Fatalf("create: %v", err)
	}
	if link.ID == 0 {
		t.Fatal("expected ID to be populated after create")
	}

	got, err := store.GetByCode("abc123")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.URL != "https://example.com" {
		t.Fatalf("url = %q", got.URL)
	}
}

func TestGormStore_DuplicateCode(t *testing.T) {
	store := newStore(t)
	if err := store.Create(&shorten.Link{Code: "dup", URL: "https://a.example"}); err != nil {
		t.Fatalf("first create: %v", err)
	}
	err := store.Create(&shorten.Link{Code: "dup", URL: "https://b.example"})
	if !errors.Is(err, shorten.ErrCodeTaken) {
		t.Fatalf("expected ErrCodeTaken, got %v", err)
	}
}

func TestGormStore_NotFound(t *testing.T) {
	store := newStore(t)
	if _, err := store.GetByCode("missing"); !errors.Is(err, shorten.ErrNotFound) {
		t.Fatalf("get: expected ErrNotFound, got %v", err)
	}
	if err := store.IncrementVisits("missing"); !errors.Is(err, shorten.ErrNotFound) {
		t.Fatalf("increment: expected ErrNotFound, got %v", err)
	}
	if err := store.Delete("missing"); !errors.Is(err, shorten.ErrNotFound) {
		t.Fatalf("delete: expected ErrNotFound, got %v", err)
	}
}

func TestGormStore_IncrementAndList(t *testing.T) {
	store := newStore(t)
	for _, c := range []string{"one", "two", "three"} {
		if err := store.Create(&shorten.Link{Code: c, URL: "https://" + c + ".example"}); err != nil {
			t.Fatalf("create %s: %v", c, err)
		}
	}

	for i := 0; i < 4; i++ {
		if err := store.IncrementVisits("two"); err != nil {
			t.Fatalf("increment: %v", err)
		}
	}
	got, _ := store.GetByCode("two")
	if got.Visits != 4 {
		t.Fatalf("visits = %d, want 4", got.Visits)
	}

	links, err := store.List(10, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(links) != 3 {
		t.Fatalf("len = %d, want 3", len(links))
	}
	// newest first => "three" created last
	if links[0].Code != "three" {
		t.Fatalf("first = %q, want three", links[0].Code)
	}
}
