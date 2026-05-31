package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadNote(t *testing.T) {
	dir := t.TempDir()

	t.Run("normalizes line endings to CRLF", func(t *testing.T) {
		path := filepath.Join(dir, "lf.txt")
		if err := os.WriteFile(path, []byte("line one\nline two\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		got, err := readNote(path)
		if err != nil {
			t.Fatalf("readNote: %v", err)
		}
		want := "line one\r\nline two\r\n"
		if got != want {
			t.Errorf("content = %q, want %q", got, want)
		}
	})

	t.Run("does not double-convert existing CRLF", func(t *testing.T) {
		path := filepath.Join(dir, "crlf.txt")
		if err := os.WriteFile(path, []byte("a\r\nb"), 0o600); err != nil {
			t.Fatal(err)
		}

		got, err := readNote(path)
		if err != nil {
			t.Fatalf("readNote: %v", err)
		}
		if want := "a\r\nb"; got != want {
			t.Errorf("content = %q, want %q", got, want)
		}
	})

	t.Run("missing file returns error", func(t *testing.T) {
		if _, err := readNote(filepath.Join(dir, "nope.txt")); err == nil {
			t.Error("expected an error for a missing file, got nil")
		}
	})
}

func TestWriteNoteRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.txt")

	// Write long content, then shorter content, to confirm the file is
	// truncated (no stale bytes from the longer write left behind).
	if err := writeNote(path, "a long first version of the note"); err != nil {
		t.Fatal(err)
	}
	if err := writeNote(path, "short"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "short" {
		t.Errorf("file = %q, want %q", got, "short")
	}
}

func TestToCRLF(t *testing.T) {
	cases := map[string]string{
		"a\nb":     "a\r\nb",
		"a\r\nb":   "a\r\nb",
		"a\nb\nc":  "a\r\nb\r\nc",
		"no break": "no break",
		"":         "",
	}
	for in, want := range cases {
		if got := toCRLF(in); got != want {
			t.Errorf("toCRLF(%q) = %q, want %q", in, got, want)
		}
	}
}
