// Package token генерирует сессионные токены и их хеши.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const size = 32

// New возвращает случайный токен для cookie и его SHA-256 для хранения в БД.
func New() (raw, hash string, err error) {
	b := make([]byte, size)
	if _, err = rand.Read(b); err != nil {
		return "", "", fmt.Errorf("generate token: %w", err)
	}
	raw = hex.EncodeToString(b)
	return raw, Hash(raw), nil
}

// Hash возвращает hex-представление SHA-256 строки.
func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
