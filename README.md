# Weather by Zipcode with Distributed Tracing

Two Go microservices that resolve the current temperature for a Brazilian zipcode (CEP), fully instrumented with OpenTelemetry and traced end to end in Zipkin through an OTEL Collector.

```
POST /  ──▶  service-a :8080  ──HTTP + W3C traceparent──▶  service-b :8081
                                                             ├──▶ ViaCEP        (span: viacep-lookup)
                                                             └──▶ WeatherAPI    (span: weather-lookup)

service-a, service-b  ──OTLP/gRPC──▶  otel-collector :4317  ──▶  zipkin :9411
```

- **service-a** — entry point. Validates that the incoming `cep` is a string of exactly 8 digits, then forwards the request to service-b and returns its response unchanged.
- **service-b** — orchestration. Resolves the city from ViaCEP, fetches the current temperature from WeatherAPI, and converts it to Celsius, Fahrenheit and Kelvin.
- **otel-collector** — receives OTLP traces from both services and exports them to Zipkin.
- **zipkin** — trace UI.

## Requirements

- Docker and Docker Compose
- A free API key from [weatherapi.com](https://www.weatherapi.com/)
- Go 1.26 (only to run the test suite outside Docker)

## Setup

Copy the example environment file and set your WeatherAPI key:

```bash
cp .env.example .env
```

```dotenv
WEATHER_API_KEY=your_weatherapi_com_key_here
```

Docker Compose reads `.env` automatically and injects the key into service-b.

## Running

```bash
docker compose up --build
```

| Service        | URL                     |
| -------------- | ----------------------- |
| service-a      | http://localhost:8080   |
| service-b      | http://localhost:8081   |
| Zipkin UI      | http://localhost:9411   |
| OTEL Collector | localhost:4317 (gRPC), localhost:4318 (HTTP) |

Shut everything down with:

```bash
docker compose down
```

## Making a request

service-a exposes a single `POST /` endpoint that takes the zipcode as a JSON string:

```bash
curl -i -X POST http://localhost:8080/ \
  -H 'Content-Type: application/json' \
  -d '{"cep":"29902555"}'
```

Successful response — `200 OK`:

```json
{
  "city": "Linhares",
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

### Error responses

| Status | Body                                    | Cause                                            |
| ------ | --------------------------------------- | ------------------------------------------------ |
| 422    | `{"message":"invalid zipcode"}`         | `cep` is not a string, or not exactly 8 digits   |
| 404    | `{"message":"can not find zipcode"}`    | Well-formed zipcode that does not exist          |
| 500    | `{"message":"internal server error"}`   | An upstream dependency failed                    |

Invalid format — `422 Unprocessable Entity`:

```bash
curl -i -X POST http://localhost:8080/ \
  -H 'Content-Type: application/json' \
  -d '{"cep":"299025"}'
```

Zipcode is a number rather than a string — `422 Unprocessable Entity`:

```bash
curl -i -X POST http://localhost:8080/ \
  -H 'Content-Type: application/json' \
  -d '{"cep":29902555}'
```

Well-formed but nonexistent zipcode — `404 Not Found`:

```bash
curl -i -X POST http://localhost:8080/ \
  -H 'Content-Type: application/json' \
  -d '{"cep":"99999999"}'
```

service-b can also be called directly, which is useful when debugging:

```bash
curl -i http://localhost:8081/weather/29902555
```

Both services expose `GET /health`.

## Viewing traces in Zipkin

1. Open http://localhost:9411
2. Click **Run Query** (leave the filters empty) to list the most recent traces, or filter by `serviceName=service-a`
3. Open a trace to see the full span tree

A successful request produces a single trace spanning both services:

```
service-a  post /                     479.1ms
service-a  └── http get               477.6ms   (call to service-b)
service-b      └── get /weather/29902555  476.6ms
service-b          ├── viacep-lookup      163.9ms
service-b          │   └── http get       163.6ms   (call to ViaCEP)
service-b          └── weather-lookup     312.5ms
service-b              └── http get       312.2ms   (call to WeatherAPI)
```

`viacep-lookup` and `weather-lookup` are the manual spans that measure each external API call. Trace context travels between the services over the W3C `traceparent` header, propagated automatically by `otelhttp`.

Traces are batched before export, so allow a couple of seconds after a request before they appear.

## Configuration

**service-a**

| Variable                      | Default                  | Description                        |
| ----------------------------- | ------------------------ | ---------------------------------- |
| `PORT`                        | `8080`                   | HTTP listen port                   |
| `SERVICE_B_URL`               | `http://localhost:8081`  | Base URL of service-b              |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317`         | OTLP gRPC endpoint of the collector |

**service-b**

| Variable                      | Default                     | Description                         |
| ----------------------------- | --------------------------- | ----------------------------------- |
| `PORT`                        | `8081`                      | HTTP listen port                    |
| `WEATHER_API_KEY`             | —                           | WeatherAPI key (required)           |
| `VIACEP_BASE_URL`             | `https://viacep.com.br`     | ViaCEP base URL                     |
| `WEATHER_API_BASE_URL`        | `https://api.weatherapi.com`| WeatherAPI base URL                 |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317`            | OTLP gRPC endpoint of the collector |

## Temperature conversion

```
F = C * 1.8 + 32
K = C + 273
```

All values are rounded to two decimal places.

## Tests

Each service is an independent Go module, so run the suites separately:

```bash
cd service-a && go test ./...
cd service-b && go test ./...
```

The tests cover zipcode validation, temperature conversion, the ViaCEP and WeatherAPI clients, and both HTTP handlers. External APIs are stubbed with `httptest`, so no network access or API key is needed.

## Project layout

```
.
├── docker-compose.yaml
├── otel-collector-config.yaml
├── .env.example
├── service-a
│   ├── main.go
│   ├── Dockerfile
│   └── internal
│       ├── handler        # POST / — validation and forwarding
│       ├── serviceb       # HTTP client for service-b
│       ├── observability  # OTEL tracer provider setup
│       └── zipcode        # zipcode format validation
└── service-b
    ├── main.go
    ├── Dockerfile
    └── internal
        ├── handler        # GET /weather/{zipcode} — orchestration
        ├── viacep         # ViaCEP client, viacep-lookup span
        ├── weather        # WeatherAPI client, weather-lookup span
        ├── temperature    # Celsius/Fahrenheit/Kelvin conversion
        ├── observability  # OTEL tracer provider setup
        └── zipcode        # zipcode format validation
```
