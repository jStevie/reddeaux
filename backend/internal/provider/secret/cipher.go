package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

var ErrEncryptionKey = errors.New("SETTINGS_ENCRYPTION_KEY must be a base64-encoded 32-byte key")

type Cipher interface {
	Encrypt(string) (string, error)
	Decrypt(string) (string, error)
	Enabled() bool
}

type aesCipher struct {
	aead cipher.AEAD
}

func New(encodedKey string) (Cipher, error) {
	encodedKey = strings.TrimSpace(encodedKey)
	if encodedKey == "" {
		return disabledCipher{}, nil
	}
	key, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil || len(key) != 32 {
		return nil, ErrEncryptionKey
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create settings cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create settings AEAD: %w", err)
	}
	return &aesCipher{aead: aead}, nil
}

func (c *aesCipher) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("create encryption nonce: %w", err)
	}
	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

func (c *aesCipher) Decrypt(encoded string) (string, error) {
	sealed, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("decode encrypted setting: %w", err)
	}
	nonceSize := c.aead.NonceSize()
	if len(sealed) < nonceSize {
		return "", errors.New("encrypted setting is too short")
	}
	plaintext, err := c.aead.Open(nil, sealed[:nonceSize], sealed[nonceSize:], nil)
	if err != nil {
		return "", fmt.Errorf("decrypt setting: %w", err)
	}
	return string(plaintext), nil
}

func (c *aesCipher) Enabled() bool { return true }

type disabledCipher struct{}

func (disabledCipher) Encrypt(string) (string, error) {
	return "", ErrEncryptionKey
}
func (disabledCipher) Decrypt(string) (string, error) {
	return "", ErrEncryptionKey
}
func (disabledCipher) Enabled() bool { return false }
