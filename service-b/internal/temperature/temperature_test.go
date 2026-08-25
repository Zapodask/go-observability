package temperature

import "testing"

func TestFromCelsius(t *testing.T) {
	tests := []struct {
		name    string
		celsius float64
		want    Temperature
	}{
		{name: "positive value", celsius: 28.5, want: Temperature{Celsius: 28.5, Fahrenheit: 83.3, Kelvin: 301.5}},
		{name: "zero", celsius: 0, want: Temperature{Celsius: 0, Fahrenheit: 32, Kelvin: 273}},
		{name: "negative value", celsius: -10, want: Temperature{Celsius: -10, Fahrenheit: 14, Kelvin: 263}},
		{name: "rounds to two decimals", celsius: 21.234, want: Temperature{Celsius: 21.23, Fahrenheit: 70.22, Kelvin: 294.23}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FromCelsius(tt.celsius)
			if got != tt.want {
				t.Errorf("FromCelsius(%v) = %+v, want %+v", tt.celsius, got, tt.want)
			}
		})
	}
}
