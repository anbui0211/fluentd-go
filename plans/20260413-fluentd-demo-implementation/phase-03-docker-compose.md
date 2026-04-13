# Phase 03: Docker Compose

**Status:** Pending
**Priority:** High
**Effort:** 5 minutes

---

## Overview

Create docker-compose.yml to orchestrate Fluentd container with volume mounts.

---

## Requirements

- Build Fluentd container from Dockerfile
- Expose port 24224 for forward protocol
- Mount config file and logs directory
- Simple, clean configuration for demo

---

## Related Files

- **docker-compose.yml** - Orchestration configuration

---

## Configuration Details

```yaml
version: '3.8'

services:
  fluentd:
    build:
      context: ./fluentd
      dockerfile: Dockerfile
    ports:
      - "24224:24224"
      - "24224:24224/udp"
    volumes:
      - ./fluentd/fluent.conf:/fluentd/etc/fluent.conf:ro
      - ./logs:/fluentd/log
    restart: unless-stopped
```

---

## Implementation Steps

1. **Create docker-compose.yml** in project root
2. **Configure Fluentd service** with build context
3. **Map ports** 24224 for forward protocol
4. **Mount volumes** for config (read-only) and logs (read-write)

---

## Success Criteria

✅ docker-compose.yml exists in project root
✅ Fluentd service configured correctly
✅ Port 24224 exposed on host
✅ Config and log volumes mounted properly

---

## Next Steps

→ [Phase 04: Go Application](phase-04-go-application.md)

---

## Validation Commands

```bash
# Build and start Fluentd
docker-compose up -d

# Verify container running
docker ps | grep fluentd

# View Fluentd logs
docker-compose logs fluentd

# Stop container
docker-compose down
```

---

## Risk Assessment

- **Risk:** Port 24224 already in use
- **Mitigation:** Check with `lsof -i :24224` or use different port
- **Risk:** Volume permission issues
- **Mitigation:** Create `./logs` directory before starting, ensure writable
