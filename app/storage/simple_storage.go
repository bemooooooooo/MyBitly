package storage

import (
	"app/utils"
	"errors"
	"time"
)

// The ShortURL struct represents a shortened URL with its original URL, short code, creation
// timestamp, and number of clicks.
// @property {string} OriginalUrl - OriginalUrl is a string that represents the original URL that will
// be shortened.
// @property {string} ShortCode - The `ShortCode` property in the `ShortURL` struct represents the
// shortened code or identifier that is used to redirect to the original URL. It is a unique string
// that is generated to provide a shorter and more manageable version of the original URL.
// @property CreatedAt - CreatedAt is a property of the ShortURL struct that represents the timestamp
// when the short URL was created. It is of type time.Time and is tagged with `json:"created_at"` for
// JSON marshaling and unmarshaling.
// @property {int} Clicks - The `Clicks` property in the `ShortURL` struct represents the number of
// times the shortened URL has been clicked or accessed.
type ShortURL struct {
	OriginalUrl string    `json:"original_url"`
	ShortCode   string    `json:"short_code"`
	CreatedAt   time.Time `json:"created_at"`
	Clicks      int       `json:"clicks"`
}

// The function `CreateShortURL` generates a short URL with a random short code of length 8 for a given
// original URL.
func CreateShortURL(url string) (ShortURL, error) {
	sc, errorSC := utils.CreateShortCode(8)
	if errorSC != nil {
		return ShortURL{}, errors.New("ошибка в создании короткого url")
	}
	return ShortURL{OriginalUrl: url, ShortCode: sc, CreatedAt: time.Now(), Clicks: 0}, nil
}

// The `func (s *ShortURL) increment()` method is a method defined on the `ShortURL` struct in Go. It
// takes a pointer receiver of type `ShortURL`, denoted by `(s *ShortURL)`, which means it can modify
// the fields of the `ShortURL` struct it is called on.
func (s *ShortURL) increment() {
	s.Clicks++
}
