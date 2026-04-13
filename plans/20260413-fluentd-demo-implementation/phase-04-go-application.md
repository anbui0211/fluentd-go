# Phase 04: Go Application

**Status:** Pending
**Priority:** High
**Effort:** 15 minutes

---

## Overview

Update main.go to use fluent-logger-golang client and create test endpoints.

---

## Requirements

- Initialize Fluentd logger on startup
- Health check endpoint (existing /health)
- Log posting endpoint (/log)
- Log viewer endpoint (/logs)
- Graceful shutdown

---

## Related Files

- **main.go** - Update with Fluentd client
- **handler/** - Use existing handler structure if applicable

---

## Implementation Details

### Fluentd Logger Configuration

```go
logger, err := fluent.New(fluent.Config{
    FluentPort: 24224,
    FluentHost: "localhost",
    TagPrefix:  "demo",
})
if err != nil {
    log.Fatalf("Failed to connect to Fluentd: %v", err)
}
defer logger.Close()
```

### Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /health | Health check |
| POST | /log | Post log message to Fluentd |
| GET | /logs | View recent logs from file |

### Log Posting Endpoint

```go
// POST /log?message=hello&level=info
func logHandler(logger *fluent.FluentLogger) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        message := r.URL.Query().Get("message")
        level := r.URL.Query().Get("level")
        if level == "" {
            level = "info"
        }

        data := map[string]string{
            "message": message,
            "level":   level,
            "time":    time.Now().Format(time.RFC3339),
        }

        err := logger.Post("app.log", data)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        respondWithJSON(w, http.StatusOK, map[string]string{
            "status": "logged",
            "message": message,
        })
    }
}
```

---

## Implementation Steps

1. **Add Fluentd import** - `github.com/fluent/fluent-logger-golang/fluent`
2. **Initialize logger** in main() before starting server
3. **Update /health endpoint** to check Fluentd connection
4. **Create /log endpoint** for posting messages
5. **Create /logs endpoint** to read from ./logs/app.*.log
6. **Add graceful shutdown** - close logger on exit

---

## Success Criteria

✅ Fluentd logger connects successfully
✅ /health endpoint returns healthy status
✅ /log endpoint accepts POST and sends to Fluentd
✅ /logs endpoint reads and displays JSON logs
✅ Graceful shutdown closes logger properly

---

## Next Steps

→ [Phase 05: Test & Validate](phase-05-test-validate.md)

---

## Risk Assessment

- **Risk:** Fluentd not running when Go app starts
- **Mitigation:** Add retry logic or fail fast with clear error message
- **Risk:** Connection errors during logging
- **Mitigation:** Log errors to console, don't crash app
- **Risk:** Log file not immediately readable
- **Mitigation:** Handle file not found, return empty array
