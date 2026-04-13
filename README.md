# Fluentd Go - Basic HTTP Server

A simple, clean HTTP server built with Go.

## Features

- **GET /** - Welcome message endpoint
- **GET /health** - Health check with uptime information
- **GET /nlu/health** - NLU API health check endpoint
- JSON responses with proper headers
- Configurable timeouts
- Error handling

## Quick Start

### Run directly

```bash
go run main.go
```

### Build and run

```bash
go build -o server main.go
./server
```

## Endpoints

### Welcome Endpoint

```bash
curl http://localhost:8080/
```

### Health Check

```bash
curl http://localhost:8080/health
```

### NLU API Health

```bash
curl http://localhost:8080/nlu/health
```

## Configuration

The server runs on port `8080` by default. Server timeouts:
- Read timeout: 15 seconds
- Write timeout: 15 seconds
- Idle timeout: 60 seconds
