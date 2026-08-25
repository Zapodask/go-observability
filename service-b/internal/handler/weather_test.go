package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/joaoemerim/go-observability/service-b/internal/viacep"
	"github.com/joaoemerim/go-observability/service-b/internal/weather"
)

type stubAddressFinder struct {
	address viacep.Address
	err     error
	calls   int
}

func (s *stubAddressFinder) FindAddress(_ context.Context, _ string) (viacep.Address, error) {
	s.calls++
	return s.address, s.err
}

type stubTemperatureFinder struct {
	celsius  float64
	err      error
	location string
	calls    int
}

func (s *stubTemperatureFinder) CurrentTemperature(_ context.Context, location string) (float64, error) {
	s.calls++
	s.location = location
	return s.celsius, s.err
}

func newTestServer(addresses AddressFinder, temperatures TemperatureFinder) *httptest.Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := http.NewServeMux()
	mux.Handle("GET /weather/{zipcode}", NewWeatherHandler(addresses, temperatures, logger))
	return httptest.NewServer(mux)
}

func TestWeatherHandlerSuccess(t *testing.T) {
	addresses := &stubAddressFinder{address: viacep.Address{City: "São Paulo", State: "SP"}}
	temperatures := &stubTemperatureFinder{celsius: 28.5}

	server := newTestServer(addresses, temperatures)
	defer server.Close()

	res, err := http.Get(server.URL + "/weather/01153000")
	if err != nil {
		t.Fatalf("unexpected request error: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	var body weatherResponse
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decoding response: %v", err)
	}

	want := weatherResponse{City: "São Paulo", TempC: 28.5, TempF: 83.3, TempK: 301.5}
	if body != want {
		t.Errorf("body = %+v, want %+v", body, want)
	}
	if temperatures.location != "São Paulo,SP" {
		t.Errorf("weather location = %q, want %q", temperatures.location, "São Paulo,SP")
	}
}

func TestWeatherHandlerErrors(t *testing.T) {
	tests := []struct {
		name         string
		zipcode      string
		addresses    *stubAddressFinder
		temperatures *stubTemperatureFinder
		wantStatus   int
		wantMessage  string
		wantLookups  int
	}{
		{
			name:         "invalid zipcode is rejected before any lookup",
			zipcode:      "123",
			addresses:    &stubAddressFinder{},
			temperatures: &stubTemperatureFinder{},
			wantStatus:   http.StatusUnprocessableEntity,
			wantMessage:  "invalid zipcode",
			wantLookups:  0,
		},
		{
			name:         "zipcode with letters is rejected",
			zipcode:      "abcdefgh",
			addresses:    &stubAddressFinder{},
			temperatures: &stubTemperatureFinder{},
			wantStatus:   http.StatusUnprocessableEntity,
			wantMessage:  "invalid zipcode",
			wantLookups:  0,
		},
		{
			name:         "unknown zipcode",
			zipcode:      "99999999",
			addresses:    &stubAddressFinder{err: viacep.ErrZipcodeNotFound},
			temperatures: &stubTemperatureFinder{},
			wantStatus:   http.StatusNotFound,
			wantMessage:  "can not find zipcode",
			wantLookups:  1,
		},
		{
			name:         "address provider failure",
			zipcode:      "29902555",
			addresses:    &stubAddressFinder{err: errors.New("boom")},
			temperatures: &stubTemperatureFinder{},
			wantStatus:   http.StatusInternalServerError,
			wantMessage:  "internal server error",
			wantLookups:  1,
		},
		{
			name:         "weather provider cannot resolve city",
			zipcode:      "29902555",
			addresses:    &stubAddressFinder{address: viacep.Address{City: "Vila Velha", State: "ES"}},
			temperatures: &stubTemperatureFinder{err: weather.ErrLocationNotFound},
			wantStatus:   http.StatusNotFound,
			wantMessage:  "can not find zipcode",
			wantLookups:  1,
		},
		{
			name:         "weather provider failure",
			zipcode:      "29902555",
			addresses:    &stubAddressFinder{address: viacep.Address{City: "Vila Velha", State: "ES"}},
			temperatures: &stubTemperatureFinder{err: errors.New("boom")},
			wantStatus:   http.StatusInternalServerError,
			wantMessage:  "internal server error",
			wantLookups:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(tt.addresses, tt.temperatures)
			defer server.Close()

			res, err := http.Get(server.URL + "/weather/" + tt.zipcode)
			if err != nil {
				t.Fatalf("unexpected request error: %v", err)
			}
			defer res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}

			var body errorResponse
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatalf("decoding response: %v", err)
			}
			if body.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", body.Message, tt.wantMessage)
			}
			if tt.addresses.calls != tt.wantLookups {
				t.Errorf("address lookups = %d, want %d", tt.addresses.calls, tt.wantLookups)
			}
		})
	}
}
