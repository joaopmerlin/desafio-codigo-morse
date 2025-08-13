package morse

import "testing"

func TestToText(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{".... . -.--   .--- ..- -.. .", "HEY JUDE"},
		{".- -... -.-.", "ABC"},
		{".... . .-.. .-.. ---", "HELLO"},
		{".... . -.--   .--- ..- -.. .   .---- ..--- ...--", "HEY JUDE 123"},
		{".... . -.--   .--- ..- -.. .   ...---...", "HEY JUDE ?"},
		{"", ""},
		{"   ", ""},
		{".... . -.--", "HEY"},
		{"....   .   -.--", "H E Y"},
		{".... . -.--   .--- ..- -.. .   -.-.--", "HEY JUDE ?"},
		{"----- .---- ..--- ...-- ....- ..... -.... --... ---.. ----.", "0123456789"},
		{".... . -.--   .--- ..- -.. .   .-.-.-", "HEY JUDE ?"},
		{".... . -.--   .--- ..- -.. .   .-..-.", "HEY JUDE ?"},
		{".... . -.--   .--- ..- -.. .   ", "HEY JUDE"},
		{"   .... . -.--   .--- ..- -.. .   ", "HEY JUDE"},
	}

	for _, tt := range tests {
		result := ToText(tt.input)
		if result != tt.expected {
			t.Errorf("ToText(%q) = %q; want %q", tt.input, result, tt.expected)
		}
	}
}
