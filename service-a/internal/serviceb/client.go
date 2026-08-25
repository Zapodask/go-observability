package serviceb

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

type Response struct {
	StatusCode int
	Body       []byte
}

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, httpClient *http.Client) *Client {
	return &Client{baseURL: baseURL, httpClient: httpClient}
}

func (c *Client) FetchWeather(ctx context.Context, zipcode string) (Response, error) {
	url := fmt.Sprintf("%s/weather/%s", c.baseURL, zipcode)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Response{}, fmt.Errorf("building service-b request: %w", err)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Response{}, fmt.Errorf("calling service-b: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Response{}, fmt.Errorf("reading service-b response: %w", err)
	}

	return Response{StatusCode: res.StatusCode, Body: body}, nil
}
