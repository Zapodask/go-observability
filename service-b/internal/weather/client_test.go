package weather

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCurrentTemperature(t *testing.T) {
	var receivedQuery, receivedKey, receivedPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedPath = r.URL.Path
		receivedQuery = r.URL.Query().Get("q")
		receivedKey = r.URL.Query().Get("key")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"current":{"temp_c":19.4}}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "secret-key", server.Client())
	celsius, err := client.CurrentTemperature(context.Background(), "Vila Velha,ES")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if celsius != 19.4 {
		t.Errorf("celsius = %v, want %v", celsius, 19.4)
	}
	if receivedPath != "/v1/current.json" {
		t.Errorf("path = %q, want %q", receivedPath, "/v1/current.json")
	}
	if receivedQuery != "Vila Velha,ES" {
		t.Errorf("query = %q, want %q", receivedQuery, "Vila Velha,ES")
	}
	if receivedKey != "secret-key" {
		t.Errorf("key = %q, want %q", receivedKey, "secret-key")
	}
}

func TestCurrentTemperatureLocationNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":1006,"message":"No matching location found."}}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "secret-key", server.Client())
	if _, err := client.CurrentTemperature(context.Background(), "Nowhere"); !errors.Is(err, ErrLocationNotFound) {
		t.Fatalf("error = %v, want %v", err, ErrLocationNotFound)
	}
}

func TestCurrentTemperatureMissingAPIKey(t *testing.T) {
	client := NewClient("http://localhost", "", http.DefaultClient)
	if _, err := client.CurrentTemperature(context.Background(), "Vila Velha,ES"); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("error = %v, want %v", err, ErrMissingAPIKey)
	}
}
