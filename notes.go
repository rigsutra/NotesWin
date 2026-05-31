package main

import (
	"os"
	"strings"
)

// readNote reads a file from disk and returns its contents with Windows (CRLF)
// line endings, which is what the Win32 edit control expects.
func readNote(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return toCRLF(string(data)), nil
}

// writeNote saves content to disk. The edit control hands us CRLF line endings;
// os.WriteFile truncates, so no stale bytes are left behind.
func writeNote(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

// toCRLF normalizes any mix of LF / CRLF line endings to CRLF.
func toCRLF(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n")
}
