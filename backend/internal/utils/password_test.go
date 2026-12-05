package utils

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("SecretPass123!")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if hash == "SecretPass123!" {
		t.Fatal("hash should not equal plaintext password")
	}

	if err := CheckPassword(hash, "SecretPass123!"); err != nil {
		t.Fatalf("CheckPassword failed on valid password: %v", err)
	}
	if err := CheckPassword(hash, "WrongPassword"); err == nil {
		t.Fatal("expected CheckPassword to fail on wrong password")
	}
}
