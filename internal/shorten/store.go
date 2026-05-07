package shorten

import "errors"

// ErrNotFound is returned when a code does not resolve to a link.
var ErrNotFound = errors.New("link not found")

// ErrCodeTaken is returned by a Store when the chosen code already exists. The
// service treats it as a collision and retries with a new code.
var ErrCodeTaken = errors.New("code already taken")

// Store is the persistence boundary for links. Keeping it an interface lets the
// service be tested against an in-memory implementation and run in production
// against GORM.
type Store interface {
	Create(link *Link) error
	GetByCode(code string) (*Link, error)
	IncrementVisits(code string) error
	List(limit, offset int) ([]Link, error)
	Delete(code string) error
}
