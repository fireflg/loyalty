package order

import "testing"

func TestCheckLuhn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		number   string
		expected bool
	}{
		{"Valid number", "12345678903", true},
		{"Invalid number", "12345678901", false},
		{"Empty string", "", false},
		{"Single digit", "5", false},
		{"Two digits - valid", "55", false},
		{"Two digits - invalid", "54", false},
		{"Visa test number", "4111111111111111", true},
		{"Invalid Visa", "4111111111111112", false},
		{"Classic test 1", "4532015112830366", true},
		{"Classic test 2", "4532015112830367", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := checkLuhn(tt.number)
			if result != tt.expected {
				t.Errorf("checkLuhn(%s) = %v, want %v", tt.number, result, tt.expected)
			}
		})
	}
}
