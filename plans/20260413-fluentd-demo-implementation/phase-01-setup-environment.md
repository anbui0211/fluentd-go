# Phase 01: Setup Environment

**Status:** Pending
**Priority:** High
**Effort:** 5 minutes

---

## Overview

Install Go dependencies and create required directory structure for the Fluentd demo.

---

## Requirements

- Install fluent-logger-golang package
- Create logs directory for output
- Clean up existing fluentd/ directory files

---

## Related Files

- **go.mod** - Add fluent logger dependency
- **./logs/** - Create output directory

---

## Implementation Steps

1. **Install fluent-logger-golang**
   ```bash
   go get github.com/fluent/fluent-logger-golang/fluent
   ```

2. **Create logs directory**
   ```bash
   mkdir -p logs
   ```

3. **Clean up fluentd directory**
   - Remove empty files: `fluentd/fluentd.go`, `fluentd/Dockerfilefluentd`
   - Keep `fluentd/fluent.conf` (will be overwritten in Phase 02)

---

## Success Criteria

✅ `go.mod` contains fluent-logger-golang dependency
✅ `./logs/` directory exists
✅ `go build` succeeds without errors

---

## Next Steps

→ [Phase 02: Fluentd Configuration](phase-02-fluentd-config.md)

---

## Risk Assessment

- **Risk:** Go module cache issues
- **Mitigation:** Run `go mod tidy` after installing package
