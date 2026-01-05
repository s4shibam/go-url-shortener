package models

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// URL represents a shortened URL entity
type URL struct {
	ID          string    `json:"id"`
	OriginalURL string    `json:"original_url"`
	ShortURL    string    `json:"short_url"`
	CreatedAt   time.Time `json:"created_at"`
}

// In-memory storage
var urlDB = make(map[string]URL)

// GenerateShortURL creates a short URL hash from the original URL
func GenerateShortURL(originalURL string) string {
	hasher := md5.New()
	hasher.Write([]byte(originalURL))
	fmt.Println("hasher: ", hasher)
	data := hasher.Sum(nil)
	fmt.Println("hasher data: ", data)
	hash := hex.EncodeToString(data)
	fmt.Println("EncodeToString: ", hash)
	fmt.Println("final string: ", hash[:8])
	return hash[:8]
}

// CreateURL creates and stores a shortened URL
func CreateURL(originalURL string) string {
	shortURL := GenerateShortURL(originalURL)
	id := shortURL
	urlDB[id] = URL{
		ID:          id,
		OriginalURL: originalURL,
		ShortURL:    shortURL,
		CreatedAt:   time.Now(),
	}
	return shortURL
}

// GetURL retrieves a URL by its ID
func GetURL(id string) (URL, error) {
	url, ok := urlDB[id]
	if !ok {
		return URL{}, errors.New("URL not found")
	}
	return url, nil
}
