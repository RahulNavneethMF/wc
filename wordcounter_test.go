package main

import (
	"strings"
	"testing"
)

func TestCountWords(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"normal sentence", "Go is fun", 3},
		{"empty string", "", 0},
		{"multiple spaces", "Go   is   fun", 3},
		{"tabs and newlines", "Go\tis\nfun", 3},
		{"leading/trailing spaces", "   Go is fun   ", 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountWords(tt.input)
			if got != tt.expected {
				t.Errorf("CountWords(%q) = %d; want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestCountLines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"single line", "Go is fun", 1},
		{"multiple lines", "Go\nis\nfun", 3},
		{"trailing newline", "Go\nis\nfun\n", 4},
		{"empty string", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountLines(tt.input)
			if got != tt.expected {
				t.Errorf("CountLines(%q) = %d; want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestCountChars(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"simple", "Go", 2},
		{"with spaces", "Go is fun", 9},
		{"unicode", "こんにちは", 5},
		{"empty", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountChars(tt.input)
			if got != tt.expected {
				t.Errorf("CountChars(%q) = %d; want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func BenchmarkCountWords(b *testing.B) {
	largeText := strings.Repeat("Go is fun! ", 10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CountWords(largeText)
	}
}
