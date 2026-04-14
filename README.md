# Fluentd Go - Logging Pipeline Demo

A learning demo showcasing a complete logging pipeline using Go, Fluentd, and Docker Compose.

**Architecture:**
```
Go App (localhost:8080) → Fluentd Container (:24224) → JSON Files (./logs/)
```

---

## Overview

This demo demonstrates how to:
- Send logs from a Go application using `fluent-logger-golang`
- Collect logs with Fluentd running in Docker
- Store logs as JSON files with automatic buffering and flushing
- View logs through HTTP endpoints

Perfect for learning log aggregation concepts or demonstrating in interviews.

---

## Features

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | Health check with Fluentd connection status |
| `/log` | POST | Post log message to Fluentd |
| `/logs` | GET | View recent logs from JSON files |

---

## Prerequisites

- **Go** 1.21+
- **Docker** & **Docker Compose**
- **curl** (for testing)

---

## Quick Start

### 1. Start Fluentd Container

```bash
docker-compose up -d
```

### 2. Start Go Application

```bash
go run main.go
```

### 3. Test the Pipeline

```bash
# Health check
curl http://localhost:8080/health

# Post logs
curl -X POST "http://localhost:8080/log?message=hello&level=info"
curl -X POST "http://localhost:8080/log?message=test&level=debug"

# Wait 5 seconds for buffer flush
sleep 5

# View logs in files
cat logs/app.*.log | jq

# Or view via API
curl http://localhost:8080/logs | jq
```

### 4. Cleanup

```bash
# Stop Go app: Ctrl+C
docker-compose down
```

---

## API Endpoints

### Health Check

Check application and Fluentd connection status.

```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2026-04-13T23:00:00+07:00",
  "fluentd": "connected"
}
```

### Post Log

Send a log message to Fluentd.

```bash
curl -X POST "http://localhost:8080/log?message=your_message&level=info"
```

**Parameters:**
- `message` (required): Log message content
- `level` (optional): Log level (default: "info")

**Response:**
```json
{
  "status": "logged",
  "message": "your_message",
  "level": "info"
}
```

### View Logs

Retrieve recent logs from JSON files.

```bash
curl http://localhost:8080/logs
```

**Response:**
```json
[
  {
    "message": "your_message",
    "level": "info",
    "time": "2026-04-13T23:00:00+07:00"
  }
]
```

---

## Project Structure

```
fluentd-go/
├── docker-compose.yml          # Docker Compose configuration
├── fluentd/
│   ├── fluent.conf             # Fluentd configuration
│   └── Dockerfile              # Fluentd container image
├── logs/                       # Log output directory (created on run)
├── main.go                     # Go application with Fluentd client
├── go.mod                      # Go dependencies
├── go.sum                      # Go dependency checksums
└── README.md                   # This file
```

---

## Configuration

### Go Application

**Port:** 8080
**Fluentd Host:** localhost:24224
**Tag Prefix:** demo

### Fluentd

**Input Plugin:** forward (port 24224)
**Output Plugin:** file with JSON formatter
**Flush Interval:** 5 seconds
**Buffer Path:** /fluentd/buffer
**Log Path:** /fluentd/log/app

### Docker Compose

**Container Name:** fluentd-go
**Exposed Ports:** 24224 (TCP/UDP)
**Volumes:**
- `./fluentd/fluent.conf:/fluentd/etc/fluent.conf:ro`
- `./logs:/fluentd/log`

---

## Development

### Install Dependencies

```bash
go get github.com/fluent/fluent-logger-golang/fluent
```

### Build

```bash
go build -o server main.go
./server
```

### Run Tests

```bash
# Start Fluentd
docker-compose up -d

# Run application
go run main.go

# In another terminal, test endpoints
curl http://localhost:8080/health
curl -X POST "http://localhost:8080/log?message=test&level=info"
```

---

## Demo Script

Perfect for interviews or learning sessions:

1. **Explain Architecture**
   - Go app sends logs via fluent-logger-golang
   - Fluentd receives via forward protocol on port 24224
   - Logs buffered and flushed every 5 seconds
   - Output stored as JSON files

2. **Start Services**
   ```bash
   docker-compose up -d
   go run main.go
   ```

3. **Show Fluentd Logs**
   ```bash
   docker-compose logs -f fluentd
   ```

4. **Post Sample Logs**
   ```bash
   curl -X POST "http://localhost:8080/log?message=demo_message&level=info"
   ```

5. **Demonstrate Buffer Behavior**
   - Wait 5 seconds, show logs appearing in files
   - Explain buffer/flush mechanism

6. **View Output**
   ```bash
   cat logs/app.*.log | jq
   ```

7. **Cleanup**
   ```bash
   docker-compose down
   ```

---

## Troubleshooting

| Issue | Solution |
|-------|----------|
| "Connection refused" | Ensure Fluentd is running: `docker-compose ps` |
| No logs appearing | Wait 5s for buffer flush, check `ls logs/` |
| Permission denied | Ensure `./logs` directory exists and is writable |
| Port 24224 in use | Stop other Fluentd instances or change port |
| Build fails | Run `go mod tidy` to update dependencies |

---

## Learning Outcomes

After completing this demo, you will understand:
- How Fluentd receives log data via forward protocol
- How to configure Fluentd input/output plugins
- How Go applications send logs using fluent-logger-golang
- How Docker Compose orchestrates services
- How Fluentd buffers and flushes data
- JSON log file structure and parsing

---

## Resources

- [fluent/fluent-logger-golang](https://github.com/fluent/fluent-logger-golang)
- [Fluentd Documentation](https://docs.fluentd.org/)
- [Fluentd Forward Protocol](https://docs.fluentd.org/input/forward)
- [Fluentd File Output Plugin](https://docs.fluentd.org/output/file)
