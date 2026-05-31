package main

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

func TestReadNote(t *testing.T) {
	dir := t.TempDir()

	t.Run("returns base name and contents", func(t *testing.T) {
		path := filepath.Join(dir, "todo.txt")
		want := "line one\nline two\n"
		if err := os.WriteFile(path, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}

		title, content, err := readNote(path)
		if err != nil {
			t.Fatalf("readNote: %v", err)
		}
		if title != "todo.txt" {
			t.Errorf("title = %q, want %q", title, "todo.txt")
		}
		if content != want {
			t.Errorf("content = %q, want %q", content, want)
		}
	})

	t.Run("empty file yields empty content", func(t *testing.T) {
		path := filepath.Join(dir, "empty.txt")
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}

		_, content, err := readNote(path)
		if err != nil {
			t.Fatalf("readNote: %v", err)
		}
		if content != "" {
			t.Errorf("content = %q, want empty", content)
		}
	})

	t.Run("missing file returns error", func(t *testing.T) {
		if _, _, err := readNote(filepath.Join(dir, "nope.txt")); err == nil {
			t.Error("expected an error for a missing file, got nil")
		}
	})
}

// TestApplySavedURI guards the save-time tab-rename bug: a save must retitle the
// note's own tab, not whichever tab happens to be selected when the (async) save
// dialog returns.
func TestApplySavedURI(t *testing.T) {
	makeNote := func(title string) *noteData {
		entry := widget.NewMultiLineEntry()
		tab := container.NewTabItem(title, entry)
		return &noteData{entry: entry, tab: tab}
	}

	first := makeNote("New Note")
	second := makeNote("Other Note")

	// Simulate the user having switched focus to the second note while the
	// save dialog for the first note was still open.
	applySavedURI(first, storage.NewFileURI(filepath.Join(t.TempDir(), "report.txt")))

	if first.tab.Text != "report.txt" {
		t.Errorf("saved note's tab = %q, want %q", first.tab.Text, "report.txt")
	}
	if second.tab.Text != "Other Note" {
		t.Errorf("unrelated tab was renamed to %q, want %q", second.tab.Text, "Other Note")
	}
	if first.uri == nil || first.uri.Name() != "report.txt" {
		t.Errorf("note uri not recorded: %v", first.uri)
	}
}
