package resp

import (
	"reflect"
	"testing"
)

func TestParseRESP(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected []string
		wantErr  bool
	}{
		{
			name:     "PING",
			input:    []byte("*1\r\n$4\r\nPING\r\n"),
			expected: []string{"PING"},
			wantErr:  false,
		},
		{
			name:     "SET key value",
			input:    []byte("*3\r\n$3\r\nSET\r\n$3\r\nkey\r\n$5\r\nvalue\r\n"),
			expected: []string{"SET", "key", "value"},
			wantErr:  false,
		},
		{
			name:     "невалидный RESP (not a massive)",
			input:    []byte("PING\r\n"),
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRESP(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseRESP() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("ParseRESP() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestFormatBulkString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "$5\r\nhello\r\n"},
		{"", "$0\r\n\r\n"},
		{"world", "$5\r\nworld\r\n"},
	}

	for _, tt := range tests {
		got := FormatBulkString(tt.input)
		if got != tt.expected {
			t.Errorf("FormatBulkString(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}
