package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunShowsHelpWhenNoCommandIsProvided(t *testing.T) {
	var out bytes.Buffer
	var err bytes.Buffer

	code := New(&out, &err).Run(nil)

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if !strings.Contains(out.String(), "Uso:") {
		t.Fatalf("expected help output, got %q", out.String())
	}
	if err.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", err.String())
	}
}

func TestRunRejectsUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	var err bytes.Buffer

	code := New(&out, &err).Run([]string{"unknown"})

	if code == 0 {
		t.Fatal("expected non-zero exit code")
	}
	if !strings.Contains(err.String(), "comando desconhecido") {
		t.Fatalf("expected unknown command error, got %q", err.String())
	}
}

func TestRunShowsVersion(t *testing.T) {
	var out bytes.Buffer
	var err bytes.Buffer

	code := New(&out, &err).Run([]string{"--version"})

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if !strings.Contains(out.String(), "versiona 0.1.0-dev") {
		t.Fatalf("expected version output, got %q", out.String())
	}
	if err.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", err.String())
	}
}
