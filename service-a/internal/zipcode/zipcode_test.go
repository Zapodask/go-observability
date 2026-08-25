package zipcode

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{name: "eight digits", value: "29902555", want: true},
		{name: "eight zeros", value: "00000000", want: true},
		{name: "seven digits", value: "2990255", want: false},
		{name: "nine digits", value: "299025555", want: false},
		{name: "empty", value: "", want: false},
		{name: "formatted with dash", value: "29902-555", want: false},
		{name: "letters", value: "2990255a", want: false},
		{name: "whitespace padded", value: "29902555 ", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValid(tt.value); got != tt.want {
				t.Errorf("IsValid(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}
