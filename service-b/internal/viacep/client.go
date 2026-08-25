package viacep

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

var ErrZipcodeNotFound = errors.New("zipcode not found")

type Address struct {
	City  string
	State string
}

type apiResponse struct {
	Localidade string `json:"localidade"`
	Uf         string `json:"uf"`
	Erro       any    `json:"erro"`
}

type Client struct {
	baseURL    string
	httpClient *http.Client
	tracer     trace.Tracer
}

func NewClient(baseURL string, httpClient *http.Client) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: httpClient,
		tracer:     otel.Tracer("service-b/viacep"),
	}
}

func (c *Client) FindAddress(ctx context.Context, zipcode string) (Address, error) {
	ctx, span := c.tracer.Start(ctx, "viacep-lookup",
		trace.WithAttributes(attribute.String("zipcode", zipcode)),
	)
	defer span.End()

	address, err := c.request(ctx, zipcode)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return Address{}, err
	}

	span.SetAttributes(
		attribute.String("address.city", address.City),
		attribute.String("address.state", address.State),
	)
	return address, nil
}

func (c *Client) request(ctx context.Context, zipcode string) (Address, error) {
	url := fmt.Sprintf("%s/ws/%s/json/", c.baseURL, zipcode)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Address{}, fmt.Errorf("building viacep request: %w", err)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Address{}, fmt.Errorf("calling viacep: %w", err)
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest, http.StatusNotFound:
		return Address{}, ErrZipcodeNotFound
	default:
		return Address{}, fmt.Errorf("viacep returned unexpected status %d", res.StatusCode)
	}

	var payload apiResponse
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return Address{}, fmt.Errorf("decoding viacep response: %w", err)
	}

	if isErrorFlagSet(payload.Erro) || payload.Localidade == "" {
		return Address{}, ErrZipcodeNotFound
	}

	return Address{City: payload.Localidade, State: payload.Uf}, nil
}

func isErrorFlagSet(value any) bool {
	switch flag := value.(type) {
	case bool:
		return flag
	case string:
		return flag == "true"
	default:
		return false
	}
}
