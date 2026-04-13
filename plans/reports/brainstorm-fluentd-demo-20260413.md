# Fluentd Demo - Brainstorm Summary

**Date:** 2026-04-13
**Goal:** Learning Fluentd concepts with Go client

---

## Problem Statement

Create a demo showing:
1. Fluentd server running in Docker container
2. Go application sending logs to Fluentd
3. Fluentd saving logs to JSON file

**Requirements:**
- Fluentd in container only (Go app runs manually)
- JSON file output format
- Learning-focused (simple over production-ready)

---

## Approaches Evaluated

### Approach 1: Minimal Learning Setup ⚠️ Rejected
- Single Fluentd container, manual docker build
- **Why rejected:** Less demo-friendly, harder to reproduce

### Approach 2: Docker Compose ✅ **SELECTED**
- docker-compose orchestrates Fluentd container
- Go app runs separately, connects to localhost:24224
- **Why selected:** One-command startup, clear structure, interview-friendly

### Approach 3: Full Manual Setup ⚠️ Rejected
- Everything manual including Docker build
- **Why rejected:** Too complex for learning goal

---

## Final Solution: Docker Compose Architecture

```
┌─────────────────┐
│   Go App        │
│   (Manual)      │
│   localhost:8080│
└────────┬────────┘
         │ fluent-logger-golang
         ▼
┌─────────────────┐
│   Fluentd       │
│   Container     │
│   :24224        │
└────────┬────────┘
         │ out_file plugin
         ▼
┌─────────────────┐
│   JSON Logs     │
│   ./logs/*.log  │
└─────────────────┘
```

### Key Components

**1. Fluentd Container** (fluentd/)
- `fluent.conf` - Configuration file
- `Dockerfile` - Fluentd image build
- Forward input on port 24224
- File output with JSON formatter

**2. Go Application** (main.go)
- fluent-logger-golang client
- HTTP endpoints for testing
- Health check endpoint
- Log posting endpoint(s)

**3. Docker Compose** (docker-compose.yml)
- Fluentd service definition
- Volume mounts: config + logs
- Port exposure: 24224

---

## Configuration Details

### fluent.conf
```conf
# Input: Receive from Go client
<source>
  @type forward
  port 24224
  bind 0.0.0.0
</source>

# Output: Write JSON to file
<match **>
  @type file
  path /fluentd/log/app
  <buffer>
    flush_mode interval
    flush_interval 5s
  </buffer>
  <format>
    @type json
  </format>
</match>
```

### Dockerfile (Fluentd)
```dockerfile
FROM fluent/fluentd:v1.16-1
USER root
RUN gem install fluent-plugin-out-http
COPY fluent.conf /fluentd/etc/
USER fluent
```

### docker-compose.yml
```yaml
services:
  fluentd:
    build: ./fluentd
    ports:
      - "24224:24224"
    volumes:
      - ./fluentd/fluent.conf:/fluentd/etc/fluent.conf
      - ./logs:/fluentd/log
```

---

## Implementation Considerations

### Risk: Network Connection
- **Issue:** Go app can't reach Fluentd container
- **Mitigation:** Use `localhost:24224` (port forward works locally)
- **Alternative:** Use Docker network name if needed

### Risk: File Permissions
- **Issue:** Container can't write to mounted volume
- **Mitigation:** Create `./logs` dir before starting, ensure writable

### Risk: Buffer Not Flushing
- **Issue:** Logs not appearing immediately
- **Mitigation:** Set `flush_interval 5s` for demo

---

## Success Criteria

✅ `docker-compose up` starts Fluentd successfully
✅ Go app connects and posts log without error
✅ JSON file created in `./logs/` directory
✅ Posted message appears in JSON file
✅ Can verify by reading file or curl endpoint

---

## Next Steps

1. **Create directory structure**
   ```
   fluentd/
   ├── fluent.conf
   └── Dockerfile
   logs/
   docker-compose.yml
   main.go (update with fluent-logger-golang)
   ```

2. **Install dependencies**
   ```bash
   go get github.com/fluent/fluent-logger-golang/fluent
   ```

3. **Implement files in order**
   - fluent.conf → Dockerfile → docker-compose.yml → main.go

4. **Test flow**
   ```bash
   docker-compose up -d
   go run main.go
   curl http://localhost:8080/log?message=test
   cat logs/app.*.log
   ```

---

## Validation Commands

```bash
# Check Fluentd is running
docker ps | grep fluentd

# Check logs directory
ls -la logs/

# Test Fluentd receives data
curl http://localhost:8080/log?message=hello

# View output
cat logs/app.*.log | jq
```

---

## Learning Outcomes

After completing this demo, you will understand:
- How Fluentd receives log data via forward protocol
- How to configure input/output plugins
- How Go apps send logs using fluent-logger-golang
- How Docker Compose orchestrates services
- How Fluentd buffers and flushes data

---

**Unresolved Questions:**
- How many test endpoints do you want in Go app? (single log endpoint vs multiple?)
- Do you need a UI to view logs or just CLI checking?

**Status:** Ready for implementation planning
