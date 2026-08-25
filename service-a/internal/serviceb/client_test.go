package serviceb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchWeather(t *testing.T) {
	var requestedPath, requestedMethod string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		requestedMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"can not find zipcode"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.Client())
	response, err := client.FetchWeather(context.Background(), "99999999")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if requestedMethod != http.MethodGet {
		t.Errorf("method = %q, want %q", requestedMethod, http.MethodGet)
	}
	if requestedPath != "/weather/99999999" {
		t.Errorf("path = %q, want %q", requestedPath, "/weather/99999999")
	}
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want %d", response.StatusCode, http.StatusNotFound)
	}
	if string(response.Body) != `{"message":"can not find zipcode"}` {
		t.Errorf("body = %q, want %q", string(response.Body), `{"message":"can not find zipcode"}`)
	}
}

func TestFetchWeatherTransportError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	client := NewClient(server.URL, server.Client())
	server.Close()

	if _, err := client.FetchWeather(context.Background(), "29902555"); err == nil {
		t.Fatal("expected an error when service-b is unreachable")
	}
}
