package validate

import "testing"

func TestEmail(t *testing.T) {
	if !Email("a@b.co") {
		t.Fatal("valid email rejected")
	}
	if Email("Name <a@b.co>") || Email("nope") {
		t.Fatal("invalid email accepted")
	}
}

func TestPassword(t *testing.T) {
	if Password("short") {
		t.Fatal("short password accepted")
	}
	if !Password("12345678") {
		t.Fatal("valid password rejected")
	}
}

func TestLogin(t *testing.T) {
	if !Login("user.name") || Login("a b") || Login("ab") {
		t.Fatal("login validation mismatch")
	}
}
