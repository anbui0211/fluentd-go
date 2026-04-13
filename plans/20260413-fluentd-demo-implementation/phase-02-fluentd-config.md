# Phase 02: Fluentd Configuration

**Status:** Pending
**Priority:** High
**Effort:** 10 minutes

---

## Overview

Create Fluentd configuration file and Dockerfile for the container.

---

## Requirements

- **fluentd/fluent.conf** - Input (forward) + output (file with JSON)
- **fluentd/Dockerfile** - Build Fluentd image with config
- Forward input on port 24224
- JSON output to /fluentd/log/app
- 5-second flush interval for demo

---

## Related Files

- **fluentd/fluent.conf** - Fluentd configuration
- **fluentd/Dockerfile** - Container image definition

---

## Configuration Details

### fluent.conf
```conf
# Input: Receive logs from Go client via forward protocol
<source>
  @type forward
  port 24224
  bind 0.0.0.0
</source>

# Output: Write logs to JSON file
<match **>
  @type file
  path /fluentd/log/app
  <buffer>
    @type file
    path /fluentd/buffer
    flush_mode interval
    flush_interval 5s
  </buffer>
  <format>
    @type json
  </format>
</match>
```

### Dockerfile
```dockerfile
FROM fluent/fluentd:v1.16-1

# Install as root to add config
USER root

# Copy configuration
COPY fluent.conf /fluentd/etc/fluent.conf

# Switch back to fluent user for security
USER fluent

# Expose forward protocol port
EXPOSE 24224
```

---

## Implementation Steps

1. **Write fluent.conf** with forward input and file output
2. **Create Dockerfile** based on fluent/fluentd:v1.16-1
3. **Verify syntax** - Ensure no typos in configuration

---

## Success Criteria

✅ fluent.conf has forward input on port 24224
✅ fluent.conf has file output with JSON formatter
✅ Dockerfile copies fluent.conf to correct location
✅ Flush interval set to 5s for immediate feedback

---

## Next Steps

→ [Phase 03: Docker Compose](phase-03-docker-compose.md)

---

## Risk Assessment

- **Risk:** File path mismatch between container and host
- **Mitigation:** Use `/fluentd/log` in container, mount `./logs` from host
- **Risk:** Buffer not flushing fast enough for demo
- **Mitigation:** Set `flush_interval 5s`
