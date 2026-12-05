package auth

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("StrongPass123")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "StrongPass123" {
		t.Fatal("password must not be stored as plain text")
	}
	if !CheckPassword(hash, "StrongPass123") {
		t.Error("correct password should match")
	}
	if CheckPassword(hash, "WrongPass123") {
		t.Error("wrong password should not match")
	}
}
