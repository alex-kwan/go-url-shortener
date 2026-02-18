package service

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	ErrNotFound         = errors.New("short code not found")
	ErrExpired          = errors.New("short code expired")
	ErrInvalidURL       = errors.New("invalid url")
	ErrInvalidAlias     = errors.New("invalid alias")
	ErrAliasExists      = errors.New("alias already exists")
	ErrInvalidExpiry    = errors.New("invalid expiry")
	aliasPattern        = regexp.MustCompile(`^[a-zA-Z0-9_-]{4,32}$`)
	generatedCodeLength = 7
	base62Chars         = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

type URL struct {
	Code           string
	OriginalURL    string
	CreatedAt      time.Time
	ExpiresAt      *time.Time
	ClickCount     int64
	LastAccessedAt *time.Time
}

type CreateURLInput struct {
	OriginalURL string
	CustomAlias string
	ExpiresAt   *time.Time
}

type URLService interface {
	Create(input CreateURLInput) (URL, error)
	Resolve(code string) (URL, error)
}

type InMemoryURLService struct {
	mu   sync.RWMutex
	urls map[string]URL
}

func NewInMemoryURLService() *InMemoryURLService {
	return &InMemoryURLService{urls: map[string]URL{}}
}

func (s *InMemoryURLService) Create(input CreateURLInput) (URL, error) {
	if !isValidURL(input.OriginalURL) {
		return URL{}, ErrInvalidURL
	}

	if input.ExpiresAt != nil && input.ExpiresAt.Before(time.Now().UTC()) {
		return URL{}, ErrInvalidExpiry
	}

	var code string
	if input.CustomAlias != "" {
		if !aliasPattern.MatchString(input.CustomAlias) {
			return URL{}, ErrInvalidAlias
		}
		code = input.CustomAlias
	} else {
		generated, err := generateCode(generatedCodeLength)
		if err != nil {
			return URL{}, err
		}
		code = generated
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.urls[code]; exists {
		return URL{}, ErrAliasExists
	}

	now := time.Now().UTC()
	record := URL{
		Code:        code,
		OriginalURL: strings.TrimSpace(input.OriginalURL),
		CreatedAt:   now,
		ExpiresAt:   input.ExpiresAt,
	}

	s.urls[code] = record
	return record, nil
}

func (s *InMemoryURLService) Resolve(code string) (URL, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	record, exists := s.urls[code]
	if !exists {
		return URL{}, ErrNotFound
	}

	now := time.Now().UTC()
	if record.ExpiresAt != nil && now.After(*record.ExpiresAt) {
		return URL{}, ErrExpired
	}

	record.ClickCount++
	record.LastAccessedAt = &now
	s.urls[code] = record

	return record, nil
}

func isValidURL(raw string) bool {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	return parsed.Host != ""
}

func generateCode(length int) (string, error) {
	builder := strings.Builder{}
	builder.Grow(length)

	for range length {
		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(base62Chars))))
		if err != nil {
			return "", err
		}
		builder.WriteByte(base62Chars[index.Int64()])
	}

	return builder.String(), nil
}
