package auth

import "testing"

func TestValid(t *testing.T) {
	if Valid("") {
		t.Fatal("empty token accepted")
	}
	if !Valid("12345678") {
		t.Fatal("8-char token rejected")
	}
}

func TestRoles(t *testing.T) {
	if got := Roles("admin"); len(got) != 2 {
		t.Fatalf("admin roles = %v, want 2 entries", got)
	}
	if got := Roles("guest"); len(got) != 1 {
		t.Fatalf("guest roles = %v, want 1 entry", got)
	}
}
