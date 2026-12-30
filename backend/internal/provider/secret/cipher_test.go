package secret

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestCipherRoundTripUsesDifferentCiphertext(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))
	provider, err := New(key)
	if err != nil {
		t.Fatal(err)
	}
	first, err := provider.Encrypt("client-secret")
	if err != nil {
		t.Fatal(err)
	}
	second, err := provider.Encrypt("client-secret")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("Encrypt() reused a nonce")
	}
	plaintext, err := provider.Decrypt(first)
	if err != nil {
		t.Fatal(err)
	}
	if plaintext != "client-secret" {
		t.Fatalf("Decrypt() = %q", plaintext)
	}
}

func TestDisabledCipherRejectsSecrets(t *testing.T) {
	provider, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Encrypt("secret"); err != ErrEncryptionKey {
		t.Fatalf("Encrypt() error = %v", err)
	}
}
