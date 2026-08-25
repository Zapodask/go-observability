package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/joaoemerim/go-observability/service-a/internal/serviceb"
	"github.com/joaoemerim/go-observability/service-a/internal/zipcode"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const maxRequestBodyBytes = 1 << 20

type WeatherFetcher interface {
	FetchWeather(ctx context.Context, zipcode string) (serviceb.Response, error)
}

type WeatherHandler struct {
	weather WeatherFetcher
	logger  *slog.Logger
}

type weatherRequest struct {
	Cep any `json:"cep"`
}

type errorResponse struct {
	Message string `json:"message"`
}

func NewWeatherHandler(weather WeatherFetcher, logger *slog.Logger) *WeatherHandler {
	return &WeatherHandler{weather: weather, logger: logger}
}

func (h *WeatherHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code, ok := decodeZipcode(w, r)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "invalid zipcode")
		return
	}

	trace.SpanFromContext(r.Context()).SetAttributes(attribute.String("zipcode", code))

	response, err := h.weather.FetchWeather(r.Context(), code)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "service-b request failed", "zipcode", code, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(response.StatusCode)
	_, _ = w.Write(response.Body)
}

func decodeZipcode(w http.ResponseWriter, r *http.Request) (string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var payload weatherRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return "", false
	}

	code, isString := payload.Cep.(string)
	if !isString || !zipcode.IsValid(code) {
		return "", false
	}

	return code, true
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{Message: message})
}
