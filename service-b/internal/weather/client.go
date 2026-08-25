package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

var (
	ErrLocationNotFound = errors.New("location not found")
	ErrMissingAPIKey    = errors.New("weather api key is not configured")
)

type apiResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	tracer     trace.Tracer
}

func NewClient(baseURL, apiKey string, httpClient *http.Client) *Client {
	return &Client{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: httpClient,
		tracer:     otel.Tracer("service-b/weather"),
	}
}

func (c *Client) CurrentTemperature(ctx context.Context, location string) (float64, error) {
	ctx, span := c.tracer.Start(ctx, "weather-lookup",
		trace.WithAttributes(attribute.String("weather.location", location)),
	)
	defer span.End()

	celsius, err := c.request(ctx, location)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return 0, err
	}

	span.SetAttributes(attribute.Float64("weather.temp_celsius", celsius))
	return celsius, nil
}

func (c *Client) request(ctx context.Context, location string) (float64, error) {
	if c.apiKey == "" {
		return 0, ErrMissingAPIKey
	}

	endpoint, err := url.Parse(c.baseURL + "/v1/current.json")
	if err != nil {
		return 0, fmt.Errorf("building weather url: %w", err)
	}

	query := endpoint.Query()
	query.Set("key", c.apiKey)
	query.Set("q", location)
	query.Set("aqi", "no")
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return 0, fmt.Errorf("building weather request: %w", err)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("calling weather api: %w", err)
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest, http.StatusNotFound:
		return 0, ErrLocationNotFound
	default:
		return 0, fmt.Errorf("weather api returned unexpected status %d", res.StatusCode)
	}

	var payload apiResponse
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return 0, fmt.Errorf("decoding weather response: %w", err)
	}

	return payload.Current.TempC, nil
}
