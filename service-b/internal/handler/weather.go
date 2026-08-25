package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/joaoemerim/go-observability/service-b/internal/temperature"
	"github.com/joaoemerim/go-observability/service-b/internal/viacep"
	"github.com/joaoemerim/go-observability/service-b/internal/weather"
	"github.com/joaoemerim/go-observability/service-b/internal/zipcode"
)

type AddressFinder interface {
	FindAddress(ctx context.Context, zipcode string) (viacep.Address, error)
}

type TemperatureFinder interface {
	CurrentTemperature(ctx context.Context, location string) (float64, error)
}

type WeatherHandler struct {
	addresses    AddressFinder
	temperatures TemperatureFinder
	logger       *slog.Logger
}

type weatherResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

type errorResponse struct {
	Message string `json:"message"`
}

func NewWeatherHandler(addresses AddressFinder, temperatures TemperatureFinder, logger *slog.Logger) *WeatherHandler {
	return &WeatherHandler{addresses: addresses, temperatures: temperatures, logger: logger}
}

func (h *WeatherHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("zipcode")
	if !zipcode.IsValid(code) {
		writeError(w, http.StatusUnprocessableEntity, "invalid zipcode")
		return
	}

	address, err := h.addresses.FindAddress(r.Context(), code)
	if errors.Is(err, viacep.ErrZipcodeNotFound) {
		writeError(w, http.StatusNotFound, "can not find zipcode")
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "address lookup failed", "zipcode", code, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	celsius, err := h.temperatures.CurrentTemperature(r.Context(), locationQuery(address))
	if errors.Is(err, weather.ErrLocationNotFound) {
		writeError(w, http.StatusNotFound, "can not find zipcode")
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "temperature lookup failed", "city", address.City, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	converted := temperature.FromCelsius(celsius)
	writeJSON(w, http.StatusOK, weatherResponse{
		City:  address.City,
		TempC: converted.Celsius,
		TempF: converted.Fahrenheit,
		TempK: converted.Kelvin,
	})
}

func locationQuery(address viacep.Address) string {
	parts := []string{address.City}
	if address.State != "" {
		parts = append(parts, address.State)
	}
	return strings.Join(parts, ",")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Message: message})
}
