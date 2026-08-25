package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/joaoemerim/go-observability/service-a/internal/serviceb"
)

type stubWeatherFetcher struct {
	response serviceb.Response
	err      error
	zipcode  string
	calls    int
}

func (s *stubWeatherFetcher) FetchWeather(_ context.Context, zipcode string) (serviceb.Response, error) {
	s.calls++
	s.zipcode = zipcode
	return s.response, s.err
}

func newTestServer(weather WeatherFetcher) *httptest.Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := http.NewServeMux()
	mux.Handle("POST /", NewWeatherHandler(weather, logger))
	return httptest.NewServer(mux)
}

func post(t *testing.T, url, body string) *http.Response {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("unexpected request error: %v", err)
	}
	return res
}

func TestWeatherHandlerForwardsValidZipcode(t *testing.T) {
	upstreamBody := `{"city":"Linhares","temp_C":28.5,"temp_F":83.3,"temp_K":301.5}`
	weather := &stubWeatherFetcher{response: serviceb.Response{
		StatusCode: http.StatusOK,
		Body:       []byte(upstreamBody),
	}}

	server := newTestServer(weather)
	defer server.Close()

	res := post(t, server.URL, `{"cep":"29902555"}`)
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("reading response: %v", err)
	}
	if string(body) != upstreamBody {
		t.Errorf("body = %q, want %q", string(body), upstreamBody)
	}
	if weather.zipcode != "29902555" {
		t.Errorf("forwarded zipcode = %q, want %q", weather.zipcode, "29902555")
	}
}

func TestWeatherHandlerPropagatesUpstreamStatus(t *testing.T) {
	tests := []struct {
		name     string
		upstream serviceb.Response
	}{
		{
			name:     "not found",
			upstream: serviceb.Response{StatusCode: http.StatusNotFound, Body: []byte(`{"message":"can not find zipcode"}`)},
		},
		{
			name:     "unprocessable entity",
			upstream: serviceb.Response{StatusCode: http.StatusUnprocessableEntity, Body: []byte(`{"message":"invalid zipcode"}`)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(&stubWeatherFetcher{response: tt.upstream})
			defer server.Close()

			res := post(t, server.URL, `{"cep":"99999999"}`)
			defer res.Body.Close()

			if res.StatusCode != tt.upstream.StatusCode {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.upstream.StatusCode)
			}

			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatalf("reading response: %v", err)
			}
			if string(body) != string(tt.upstream.Body) {
				t.Errorf("body = %q, want %q", string(body), string(tt.upstream.Body))
			}
		})
	}
}

func TestWeatherHandlerRejectsInvalidPayloads(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "zipcode as number", body: `{"cep":29902555}`},
		{name: "zipcode as boolean", body: `{"cep":true}`},
		{name: "zipcode as null", body: `{"cep":null}`},
		{name: "zipcode as object", body: `{"cep":{"value":"29902555"}}`},
		{name: "zipcode too short", body: `{"cep":"2990255"}`},
		{name: "zipcode too long", body: `{"cep":"299025555"}`},
		{name: "zipcode with dash", body: `{"cep":"29902-555"}`},
		{name: "zipcode with letters", body: `{"cep":"2990255a"}`},
		{name: "missing field", body: `{}`},
		{name: "malformed json", body: `{"cep":`},
		{name: "empty body", body: ``},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			weather := &stubWeatherFetcher{}
			server := newTestServer(weather)
			defer server.Close()

			res := post(t, server.URL, tt.body)
			defer res.Body.Close()

			if res.StatusCode != http.StatusUnprocessableEntity {
				t.Errorf("status = %d, want %d", res.StatusCode, http.StatusUnprocessableEntity)
			}

			var payload errorResponse
			if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
				t.Fatalf("decoding response: %v", err)
			}
			if payload.Message != "invalid zipcode" {
				t.Errorf("message = %q, want %q", payload.Message, "invalid zipcode")
			}
			if weather.calls != 0 {
				t.Errorf("service-b calls = %d, want 0", weather.calls)
			}
		})
	}
}

func TestWeatherHandlerUpstreamFailure(t *testing.T) {
	server := newTestServer(&stubWeatherFetcher{err: errors.New("connection refused")})
	defer server.Close()

	res := post(t, server.URL, `{"cep":"29902555"}`)
	defer res.Body.Close()

	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusInternalServerError)
	}

	var payload errorResponse
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if payload.Message != "internal server error" {
		t.Errorf("message = %q, want %q", payload.Message, "internal server error")
	}
}
