package utils

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHash(t *testing.T) {
	hashed, err := Hash("s3cret-password")
	if err != nil {
		t.Fatalf("Hash returned unexpected error: %v", err)
	}
	if hashed == "" {
		t.Fatal("Hash returned an empty string")
	}
	if hashed == "s3cret-password" {
		t.Fatal("Hash returned the plaintext password unchanged")
	}
	if !strings.HasPrefix(hashed, "$2a$") && !strings.HasPrefix(hashed, "$2b$") {
		t.Errorf("Hash did not return a bcrypt hash, got %q", hashed)
	}
}

func TestHash_ProducesUniqueSaltPerCall(t *testing.T) {
	first, err := Hash("same-password")
	if err != nil {
		t.Fatalf("Hash returned unexpected error: %v", err)
	}
	second, err := Hash("same-password")
	if err != nil {
		t.Fatalf("Hash returned unexpected error: %v", err)
	}
	if first == second {
		t.Error("Hash produced identical output for two calls with the same password; expected different salts")
	}
}

func TestHash_VerifiableWithBcrypt(t *testing.T) {
	hashed, err := Hash("correct-password")
	if err != nil {
		t.Fatalf("Hash returned unexpected error: %v", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte("correct-password")); err != nil {
		t.Errorf("expected correct password to match hash, got error: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte("wrong-password")); err == nil {
		t.Error("expected wrong password to not match hash, got nil error")
	}
}

func TestHash_RejectsPasswordOver72Bytes(t *testing.T) {
	// bcrypt only handles up to 72 bytes of input.
	tooLong := strings.Repeat("a", 73)
	if _, err := Hash(tooLong); err == nil {
		t.Error("expected an error for a password longer than 72 bytes, got nil")
	}
}
