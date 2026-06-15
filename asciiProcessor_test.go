package main

import (
	"fmt"
	"strings"
	"testing"
)

func fullMockBanner() []string {
	numChars := 95
	linesPerChar := 9
	totalLines := numChars * linesPerChar
	banner := make([]string, totalLines)
	for i := range banner {
		banner[i] = ""
	}
	for c := 0; c < numChars; c++ {
		base := c * 9
		ch := ' ' + c
		for row := 0; row < 8; row++ {
			banner[base+1+row] = strings.Repeat(fmt.Sprintf("%c", ch), row+1)
		}
	}
	return banner
}

func buildExpected(char rune) string {
	var sb strings.Builder
	for row := 0; row < 8; row++ {
		sb.WriteString(strings.Repeat(string(char), row+1))
		sb.WriteByte('\n')
	}
	return sb.String()
}

func buildExpectedA() string {
	return buildExpected('A')
}

func TestBuildBanner_Basic(t *testing.T) {
	banner := fullMockBanner()
	result := buildBanner("A", banner)
	expected := buildExpectedA()
	if result != expected {
		t.Errorf("buildBanner(\"A\", ...) = %q, want %q", result, expected)
	}
}

func TestBuildBanner_MultipleChars(t *testing.T) {
	banner := fullMockBanner()
	result := buildBanner("AB", banner)
	lines := strings.Split(result, "\n")
	if len(lines) < 9 {
		t.Fatalf("expected at least 9 lines, got %d", len(lines))
	}
	for row := 0; row < 8; row++ {
		expectedRow := strings.Repeat("A", row+1) + strings.Repeat("B", row+1)
		if lines[row] != expectedRow {
			t.Errorf("row %d: expected %q, got %q", row, expectedRow, lines[row])
		}
	}
}

func TestBuildBanner_EmptyInput(t *testing.T) {
	banner := fullMockBanner()
	result := buildBanner("", banner)
	if result != "" {
		t.Errorf("buildBanner(\"\", banner) = %q, want empty string", result)
	}
}

func TestBuildBanner_WithNewline(t *testing.T) {
	banner := fullMockBanner()
	result := buildBanner("A\nB", banner)
	lines := strings.Split(result, "\n")
	// 8 rows for A + 8 rows for B = 16 rows, trailing split gives 17 entries
	if len(lines) < 17 {
		t.Fatalf("expected at least 17 lines for 'A\\nB', got %d", len(lines))
	}
	// First 8 rows should be A, next 8 should be B
	for row := 0; row < 8; row++ {
		if lines[row] != strings.Repeat("A", row+1) {
			t.Errorf("row %d (A block): expected %q, got %q", row, strings.Repeat("A", row+1), lines[row])
		}
	}
	for row := 0; row < 8; row++ {
		if lines[8+row] != strings.Repeat("B", row+1) {
			t.Errorf("row %d (B block): expected %q, got %q", 8+row, strings.Repeat("B", row+1), lines[8+row])
		}
	}
}

func TestBuildBanner_LeadingNewline(t *testing.T) {
	banner := fullMockBanner()
	result := buildBanner("\nA", banner)
	// First line is empty, so it should output just a newline, then render A
	lines := strings.Split(result, "\n")
	if len(lines) < 10 {
		t.Fatalf("expected at least 10 lines, got %d", len(lines))
	}
	if lines[0] != "" {
		t.Errorf("first line should be empty from leading newline, got %q", lines[0])
	}
}

func TestBuildBanner_EscapedNewline(t *testing.T) {
	banner := fullMockBanner()
	result := buildBanner("A\\nB", banner)
	// "\\n" is replaced with actual newline, so same as "A\nB"
	lines := strings.Split(result, "\n")
	if len(lines) < 17 {
		t.Fatalf("expected at least 17 lines, got %d", len(lines))
	}
	for row := 0; row < 8; row++ {
		if lines[row] != strings.Repeat("A", row+1) {
			t.Errorf("row %d (A block): expected %q, got %q", row, strings.Repeat("A", row+1), lines[row])
		}
	}
}

func TestBuildBanner_OutOfRangeChars(t *testing.T) {
	banner := fullMockBanner()
	result := buildBanner("\x00\x01\x7f", banner)
	lines := strings.Split(result, "\n")
	if len(lines) != 9 {
		t.Fatalf("expected 9 lines (8 rows + trailing), got %d", len(lines))
	}
	for _, line := range lines[:8] {
		if line != "" {
			t.Errorf("expected empty row for out-of-range chars, got %q", line)
		}
	}
}

func TestGetBanner_InvalidName(t *testing.T) {
	_, err := GetBanner("invalid")
	if err == nil {
		t.Error("GetBanner(\"invalid\") should return an error")
	}
}

func TestGetBanner_ValidNames(t *testing.T) {
	valid := []string{"standard", "shadow", "thinkertoy"}
	for _, name := range valid {
		banner, err := GetBanner(name)
		if err != nil {
			t.Errorf("GetBanner(%q) returned error: %v", name, err)
		}
		if len(banner) == 0 {
			t.Errorf("GetBanner(%q) returned empty banner", name)
		}
	}
}

func TestProcessor_InvalidStyle(t *testing.T) {
	result := processor("hello", "invalid")
	if result != "" {
		t.Errorf("processor with invalid style should return empty, got %q", result)
	}
}

func TestProcessor_Valid(t *testing.T) {
	result := processor("Hello", "standard")
	if result == "" {
		t.Error("processor(\"Hello\", \"standard\") should return non-empty result")
	}
}
