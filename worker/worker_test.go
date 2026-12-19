package worker

import "testing"

func TestProcess(t *testing.T) {
	if Process("") {
		t.Fatal("empty job accepted")
	}
	if !Process("send-email") {
		t.Fatal("non-empty job not accepted")
	}
}

func TestQueue(t *testing.T) {
	if Queue() != "default" {
		t.Fatalf("Queue = %q, want default", Queue())
	}
}
