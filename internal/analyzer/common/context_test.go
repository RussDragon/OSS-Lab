package common

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractWindow(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	content := "line1\nline2\nline3\nline4\nline5\n"
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	result, err := ExtractWindow(testFile, 3, 1)
	if err != nil {
		t.Fatalf("ExtractWindow failed: %v", err)
	}

	expected := "line2\nline3\nline4"
	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}

func TestExtractLinesExact(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	content := "line1\nline2\nline3\nline4\nline5\n"
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	result, err := ExtractLinesExact(testFile, 2, 4)
	if err != nil {
		t.Fatalf("ExtractLinesExact failed: %v", err)
	}

	expected := "line2\nline3\nline4"
	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}
}
