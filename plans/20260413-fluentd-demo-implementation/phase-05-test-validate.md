# Phase 05: Test & Validate

**Status:** Pending
**Priority:** High
**Effort:** 10 minutes

---

## Overview

Test and validate the complete Fluentd logging pipeline end-to-end.

---

## Requirements

- Verify Fluentd container starts successfully
- Verify Go app connects to Fluentd
- Verify logs appear in JSON files
- Verify all endpoints work correctly
- Clean shutdown validation

---

## Test Cases

### 1. Infrastructure Test
```bash
# Start Fluentd
docker-compose up -d

# Verify container running
docker ps | grep fluentd

# Check container logs
docker-compose logs fluentd
```

**Expected:** Container running, no errors in logs

---

### 2. Connection Test
```bash
# Start Go app
go run main.go

# Should see: "Server starting on :8080..."
# Should see: "Connected to Fluentd"
```

**Expected:** App starts without Fluentd connection error

---

### 3. Health Check Test
```bash
curl http://localhost:8080/health
```

**Expected:**
```json
{
  "status": "healthy",
  "timestamp": "2026-04-13T...",
  "uptime": "..."
}
```

---

### 4. Log Posting Test
```bash
# Post single log
curl -X POST "http://localhost:8080/log?message=hello&level=info"

# Post multiple logs
curl -X POST "http://localhost:8080/log?message=test1&level=debug"
curl -X POST "http://localhost:8080/log?message=test2&level=error"
```

**Expected:**
```json
{
  "status": "logged",
  "message": "hello"
}
```

---

### 5. File Output Test
```bash
# Wait 5s for buffer flush
sleep 5

# Check log files exist
ls -la logs/

# View log content
cat logs/app.*.log | jq
```

**Expected:**
- JSON files exist in ./logs/
- Each log entry contains: message, level, time
- Multiple entries appear in buffer file

---

### 6. Log Viewer Test
```bash
curl http://localhost:8080/logs
```

**Expected:** JSON array of log entries

---

### 7. Shutdown Test
```bash
# Stop Go app (Ctrl+C)
# Should see: "Closing Fluentd logger..."

# Stop Fluentd
docker-compose down

# Verify cleanup
docker ps | grep fluentd  # Should return empty
```

---

## Validation Checklist

- [ ] Fluentd container builds successfully
- [ ] Fluentd starts without errors
- [ ] Go app connects to Fluentd
- [ ] Health endpoint returns 200
- [ ] Log posting returns 200
- [ ] JSON files created in ./logs/
- [ ] Log entries contain correct data
- [ ] Log viewer endpoint works
- [ ] Graceful shutdown works
- [ ] docker-compose down cleans up

---

## Success Criteria

✅ All test cases pass
✅ End-to-end flow works: Go → Fluentd → File
✅ JSON output readable and parseable
✅ Demo can be reproduced from scratch

---

## Demo Script

For interview/learning purposes, follow this script:

1. **Show architecture diagram** (explain components)
2. **Start Fluentd:** `docker-compose up -d`
3. **Show Fluentd logs:** `docker-compose logs -f fluentd`
4. **Start Go app:** `go run main.go`
5. **Post logs:** `curl -X POST "http://localhost:8080/log?message=demo"`
6. **View output:** `cat logs/app.*.log | jq`
7. **Explain buffer/flush behavior**
8. **Clean shutdown:** Ctrl+C + `docker-compose down`

---

## Common Issues & Solutions

| Issue | Solution |
|-------|----------|
| "Connection refused" | Ensure Fluentd running: `docker-compose ps` |
| No logs appearing | Wait 5s for buffer flush, check `ls logs/` |
| Permission denied | Ensure `./logs` directory exists and is writable |
| Port 24224 in use | Stop other Fluentd or change port |

---

## Risk Assessment

- **Risk:** Buffer doesn't flush fast enough
- **Mitigation:** Set flush_interval to 5s, document wait time
- **Risk:** Demo fails during presentation
- **Mitigation:** Practice demo script, have backup explanation ready
