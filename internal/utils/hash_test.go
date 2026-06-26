package utils

import "testing"

func TestSHA256(t *testing.T) {
	got := SHA256([]byte("versiona"))
	want := "a09e218b477fdc9dd3215ee90a62f146bf07c848577132a74bc2c2ecb18d7876"

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
