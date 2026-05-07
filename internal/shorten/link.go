package shorten

import (
	"crypto/rand"
	"time"
)

// Link is a single shortened URL and its visit counter.
type Link struct {
	ID        uint      `gorm:"primaryKey" json:"-"`
	Code      string    `gorm:"uniqueIndex;size:16" json:"code"`
	URL       string    `gorm:"not null" json:"url"`
	Visits    int64     `json:"visits"`
	CreatedAt time.Time `json:"created_at"`
}

const codeAlphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// GenerateCode returns a random base62 string of length n. It is the default
// code generator; the service accepts any func() string so tests can inject a
// deterministic one.
func GenerateCode(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		// crypto/rand failing is catastrophic and not something a caller can fix.
		panic("shorten: unable to read random bytes: " + err.Error())
	}
	for i, b := range buf {
		buf[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}
	return string(buf)
}
