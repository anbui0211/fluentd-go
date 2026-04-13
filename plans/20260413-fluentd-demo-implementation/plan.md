# Fluentd Demo Implementation Plan

**Status:** In Progress
**Created:** 2026-04-13
**Goal:** Build a learning demo showing Go app → Fluentd → JSON file logging pipeline

---

## Overview

Simple demo demonstrating Fluentd log collection with Go client using Docker Compose.

**Architecture:**
```
Go App (localhost:8080) → Fluentd Container (:24224) → JSON Files (./logs/)
```

---

## Phases

| Phase | Status | Description |
|-------|--------|-------------|
| [01-setup-environment](phase-01-setup-environment.md) | Pending | Install dependencies, create structure |
| [02-fluentd-config](phase-02-fluentd-config.md) | Pending | Configure Fluentd (fluent.conf + Dockerfile) |
| [03-docker-compose](phase-03-docker-compose.md) | Pending | Docker Compose orchestration |
| [04-go-application](phase-04-go-application.md) | Pending | Update main.go with fluent-logger-golang |
| [05-test-validate](phase-05-test-validate.md) | Pending | Test and validate end-to-end flow |

---

## Success Criteria

✅ `docker-compose up` starts Fluentd successfully
✅ Go app connects and posts log without error
✅ JSON files created in `./logs/` directory
✅ Posted messages appear in JSON files
✅ Health endpoints work
✅ Clean shutdown possible

---

## Related Files

- **Brainstorm report:** [brainstorm-fluentd-demo-20260413.md](../reports/brainstorm-fluentd-demo-20260413.md)
- **Project root:** `/Users/anbui/Workspace/side-project/fluentd-go/`
