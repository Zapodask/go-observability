package viacep

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFindAddress(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		body        string
		wantAddress Address
		wantErr     error
	}{
		{
			name:        "found",
			status:      http.StatusOK,
			body:        `{"cep":"29902-555","localidade":"Linhares","uf":"ES"}`,
			wantAddress: Address{City: "Linhares", State: "ES"},
		},
		{
			name:    "error flag as boolean",
			status:  http.StatusOK,
			body:    `{"erro":true}`,
			wantErr: ErrZipcodeNotFound,
		},
		{
			name:    "error flag as string",
			status:  http.StatusOK,
			body:    `{"erro":"true"}`,
			wantErr: ErrZipcodeNotFound,
		},
		{
			name:    "empty city",
			status:  http.StatusOK,
			body:    `{"localidade":"","uf":""}`,
			wantErr: ErrZipcodeNotFound,
		},
		{
			name:    "bad request",
			status:  http.StatusBadRequest,
			body:    ``,
			wantErr: ErrZipcodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requestedPath string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestedPath = r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := NewClient(server.URL, server.Client())
			address, err := client.FindAddress(context.Background(), "29902555")

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if address != tt.wantAddress {
				t.Errorf("address = %+v, want %+v", address, tt.wantAddress)
			}
			if requestedPath != "/ws/29902555/json/" {
				t.Errorf("requested path = %q, want %q", requestedPath, "/ws/29902555/json/")
			}
		})
	}
}

func TestFindAddressUnexpectedStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL, server.Client())
	if _, err := client.FindAddress(context.Background(), "29902555"); err == nil {
		t.Fatal("expected an error for a 500 response")
	} else if errors.Is(err, ErrZipcodeNotFound) {
		t.Fatalf("error = %v, want a non not-found error", err)
	}
}
