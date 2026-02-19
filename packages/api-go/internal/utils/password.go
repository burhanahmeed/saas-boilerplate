package utils

import (
	"crypto/rand"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"strconv"
)

const (
	SaltLength   = 16
	KeyLength    = 64
	Iterations   = 100000
)

// HashPassword creates a hashed password with salt
func HashPassword(password string) (string, error) {
	salt, err := generateSalt()
	if err != nil {
		return "", err
	}

	hash, err := hashWithSalt(password, salt)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(salt) + "." + hash, nil
}

// VerifyPassword checks if a password matches the hash
func VerifyPassword(password, hash string) (bool, error) {
	parts := splitHash(hash)
	if len(parts) != 2 {
		return false, fmt.Errorf("invalid hash format")
	}

	salt, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return false, err
	}

	newHash, err := hashWithSalt(password, salt)
	if err != nil {
		return false, err
	}

	return newHash == parts[1], nil
}

func generateSalt() ([]byte, error) {
	salt := make([]byte, SaltLength)
	_, err := rand.Read(salt)
	if err != nil {
		return nil, err
	}
	return salt, nil
}

func hashWithSalt(password string, salt []byte) (string, error) {
	hash := sha512.New512_256()
	hash.Write(salt)

	for i := 0; i < Iterations; i++ {
		hash.Write([]byte(password))
		hash.Write(salt)
		hash.Write([]byte(strconv.Itoa(i)))
	}

	return base64.StdEncoding.EncodeToString(hash.Sum(nil)), nil
}

func splitHash(hash string) []string {
	// Find the first dot separator
	for i, c := range hash {
		if c == '.' {
			return []string{hash[:i], hash[i+1:]}
		}
	}
	return []string{hash}
}

// GenerateResetToken creates a random token for password reset
func GenerateResetToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
