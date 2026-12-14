package api

import "testing"

func TestStatus(t *testing.T) {
	if Status(500) != "error" {
		t.Fatal("500 not classified as error")
	}
	if Status(404) != "client-error" {
		t.Fatal("404 not classified as client-error")
	}
	if Status(200) != "ok" {
		t.Fatal("200 not classified as ok")
	}
}

func TestVersion(t *testing.T) {
	if Version() != "v1" {
		t.Fatalf("Version = %q, want v1", Version())
	}
}
