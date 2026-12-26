package helper

import "testing"

func TestFormatErrorMessage(t *testing.T) {
	tests := map[string]string{
		"":                 "",
		"bad request":      "Bad request.",
		"Key: is required": "Key: is required.",
		"404 not found.":   "404 not found.",
		"élan":             "Élan.",
		InvalidToken:       "Invalid token. Please try again.",
	}
	for in, want := range tests {
		if got := FormatErrorMessage(in); got != want {
			t.Errorf("FormatErrorMessage(%q) = %q, want %q", in, got, want)
		}
	}
}
