# PulseCheck Checker Service

URL health checking service for PulseCheck.

## Overview

The Checker Service performs HTTP health checks on URLs and returns:
- Status (UP/DOWN)
- Response time in milliseconds
- Timestamp of check

## Features

- ✅ HTTP/HTTPS URL checking
- ⏱️ Response time measurement
- 🔄 Timeout handling (5 seconds)
- 🎯 Status code validation (2xx-3xx = UP)

## Prerequisites

- Go 1.25+
- [pulse-check-apis](https://github.com/impruthvi/pulse-check-apis)
- OpenTelemetry Collector (optional, for tracing)

## Installation

```bash
# Clone repository
git clone https://github.com/impruthvi/pulse-check-checker
cd pulse-check-checker

# Download dependencies
go mod download
```

## Configuration

Create a `.env` file (optional):

```env
OTLP_ENDPOINT=localhost:4317
```

### Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `OTLP_ENDPOINT` | OpenTelemetry collector endpoint | `localhost:4317` | ❌ |

## Running the Service

### Locally

```bash
go run main.go
```

The service will start on port **50052**.

### Using Docker

```bash
# Build image
docker build -t checkerd .

# Run container
docker run -p 50052:50052 checkerd
```

## Testing with grpcurl

**Note:** You need the proto file from [pulse-check-apis](https://github.com/impruthvi/pulse-check-apis). Clone i first:

```bash
# Clone the APIs repo (one-time setup)
git clone https://github.com/impruthvi/pulse-check-apis.git

# Test the service
grpcurl -plaintext \
  -d '{"monitor_id": "123", "url": "https://example.com"}' \
  -proto=pulse-check-apis/checker/v1/checker.proto \
  localhost:50052 \
  checker.v1.CheckerService/CheckURL
```