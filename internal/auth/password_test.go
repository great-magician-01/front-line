package auth

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("unexpected format: %s", hash)
	}
	if err := ValidatePasswordHash(hash); err != nil {
		t.Fatalf("validate generated hash: %v", err)
	}
	ok, err := VerifyPassword(hash, "correct horse battery staple")
	if err != nil || !ok {
		t.Fatalf("verify correct password: ok=%v err=%v", ok, err)
	}
	ok, err = VerifyPassword(hash, "wrong password")
	if err != nil || ok {
		t.Fatalf("verify wrong password: ok=%v err=%v", ok, err)
	}
	hash2, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("second hash: %v", err)
	}
	if hash == hash2 {
		t.Fatal("expected unique salts for repeated hashes")
	}
}

func TestGeneratePassword(t *testing.T) {
	first, err := GeneratePassword()
	if err != nil {
		t.Fatalf("generate password: %v", err)
	}
	second, err := GeneratePassword()
	if err != nil {
		t.Fatalf("generate second password: %v", err)
	}
	if len(first) != 43 || strings.ContainsAny(first, "+/=") {
		t.Fatalf("unexpected generated password length or alphabet: len=%d", len(first))
	}
	if first == second {
		t.Fatal("expected independently generated passwords to differ")
	}
	hash, err := HashPassword(first)
	if err != nil {
		t.Fatalf("hash generated password: %v", err)
	}
	ok, err := VerifyPassword(hash, first)
	if err != nil || !ok {
		t.Fatalf("verify generated password: ok=%v err=%v", ok, err)
	}
}

func TestInvalidHashesAndPasswords(t *testing.T) {
	cases := []string{
		"",
		"plain-text",
		"$argon2i$v=19$m=65536,t=3,p=2$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=1,t=3,p=2$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=65536,t=3,p=2$bad!salt$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=65536,t=3,p=2$c2FsdHNhbHRzYWx0$short",
	}
	for _, c := range cases {
		if err := ValidatePasswordHash(c); err == nil {
			t.Fatalf("expected invalid hash: %q", c)
		}
		if ok, err := VerifyPassword(c, "anything"); err == nil && ok {
			t.Fatalf("invalid hash verified successfully: %q", c)
		}
	}
	if _, err := HashPassword(""); err == nil {
		t.Fatal("expected error for empty password")
	}
	if _, err := HashPassword(strings.Repeat("a", maxPasswordBytes+1)); err == nil {
		t.Fatal("expected error for overlong password")
	}
}

func TestTokens(t *testing.T) {
	a, err := NewToken(32)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	b, err := NewToken(32)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	if a == b || len(a) < 40 {
		t.Fatalf("unexpected tokens: %q %q", a, b)
	}
	if !ConstantTimeEqual(a, a) || ConstantTimeEqual(a, b) {
		t.Fatal("constant time comparison mismatch")
	}
	if len(HashToken(a)) != 32 {
		t.Fatal("unexpected token digest length")
	}
}
