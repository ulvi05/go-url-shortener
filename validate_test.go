package main

import "testing"

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"plain https", "https://google.com", "https://google.com", false},
		{"plain http", "http://example.com/a?b=1", "http://example.com/a?b=1", false},
		{"trims spaces", "  https://go.dev  ", "https://go.dev", false},
		{"uppercase scheme", "HTTPS://go.dev", "https://go.dev", false},

		{"empty", "", "", true},
		{"only spaces", "   ", "", true},
		{"no scheme", "google.com", "", true},
		{"javascript", "javascript:alert(1)", "", true},
		{"ftp", "ftp://files.com", "", true},
		{"no host", "https://", "", true},
		{"phishing @", "https://google.com@evil.com", "", true},
		{"own domain", "http://localhost:8080/abc123", "", true},
		{"too long", "https://a.com/" + string(make([]byte, 3000)), "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateURL(tt.input, "localhost:8080")

			if (err != nil) != tt.wantErr {
				t.Fatalf("validateURL(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("validateURL(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
