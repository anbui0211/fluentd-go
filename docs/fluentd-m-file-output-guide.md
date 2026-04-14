# Fluentd File Output - Implementation Guide

## Overview
Hướng dẫn chi tiết cách cấu hình Fluentd để lưu logs vào files với rotation, buffering và các best practices.

---

## Table of Contents
1. [Basic Configuration](#1-basic-configuration)
2. [Advanced Configuration](#2-advanced-configuration)
3. [Full Production Config](#3-full-production-config)
4. [Client Implementation](#4-client-implementation)
5. [File Structure & Rotation](#5-file-structure--rotation)
6. [Docker Setup](#6-docker-setup)
7. [Monitoring & Troubleshooting](#7-monitoring--troubleshooting)
8. [Best Practices](#8-best-practices)

---

## 1. Basic Configuration

### Minimal File Output Config

```xml
<match myapp.**>
  @type file
  path /var/log/fluentd/myapp.log
  <buffer>
    flush_interval 10s
  </buffer>
</match>
```

**Cách hoạt động:**
- Nhận tất cả messages có tag bắt đầu bằng `myapp.`
- Ghi vào file `/var/log/fluentd/myapp.log`
- Flush buffer mỗi 10 giây

### Tag Patterns

| Pattern | Matches | Example |
|---------|---------|---------|
| `myapp.**` | Tất cả tags bắt đầu bằng `myapp.` | `myapp.prod`, `myapp.dev.users` |
| `myapp.prod.*` | Chỉ tags `myapp.prod.*` | `myapp.prod.users` ✅, `myapp.dev.users` ❌ |
| `**` | Tất cả tags | Mọi thứ |
| `{a,b}.**` | Tags `a.**` hoặc `b.**` | `a.prod`, `b.prod` |

---

## 2. Advanced Configuration

### 2.1. File Output với Time-based Rotation

```xml
<match myapp.**>
  @type file
  path /var/log/fluentd/myapp.${tag}.%Y%m%d_%H.log

  <buffer time,tag>
    @type file
    path /var/log/fluentd/buffer/myapp.*_buffer

    # Time-based rotation
    timekey 3600              # Rotate mỗi 1 giờ
    timekey_wait 10           # Đợi 10s trước khi rotate (cho late data)
    timekey_use_utc true      # Dùng UTC thay vì local time

    # Flush settings
    flush_mode interval       # Flush theo interval
    flush_interval 30s        # Flush mỗi 30s

    # Chunk settings
    chunk_limit_size 100m     # Max 100MB mỗi chunk
    chunk_limit_records 100000 # Max 100k records mỗi chunk

    # Buffer limits
    total_limit_size 50g      # Tổng buffer limit 50GB
    overflow_action throw     # Throw error khi buffer đầy
  </buffer>

  # Output format
  <format>
    @type json                # JSON format
  </format>

  # Inject additional fields
  <inject>
    time_key timestamp        # Thêm timestamp field
    time_format %Y-%m-%dT%H:%M:%S%z
    tag_key tag               # Thêm tag field
  </inject>
</match>
```

### 2.2. Multiple Output Levels

```xml
# Info logs
<match myapp.info.**>
  @type file
  path /var/log/fluentd/info.%Y%m%d.log
  <buffer>
    flush_interval 60s
    chunk_limit_size 100m
  </buffer>
</match>

# Error logs (flush nhanh hơn)
<match myapp.error.**>
  @type file
  path /var/log/fluentd/error.%Y%m%d.log
  <buffer>
    flush_interval 5s
    chunk_limit_size 10m
  </buffer>
</match>

# Debug logs (có thể disable trong production)
<match myapp.debug.**>
  @type file
  path /var/log/fluentd/debug.%Y%m%d.log
  <buffer>
    flush_interval 120s
    chunk_limit_size 50m
  </buffer>
</match>
```

### 2.3. Output Format Options

#### JSON Format
```xml
<format>
  @type json
</format>
```
Output:
```json
{"timestamp":"2026-04-14T14:30:22+0700","tag":"myapp.info","message":"User logged in","user_id":123}
```

#### Single Line Format
```xml
<format>
  @type single_value
  message_key message
</format>
```
Output:
```
2026-04-14T14:30:22+0700 myapp.info User logged in
```

#### LTSV (Labeled Tab-Separated Values)
```xml
<format>
  @type ltsv
</format>
```
Output:
```
timestamp:2026-04-14T14:30:22+0700	tag:myapp.info	message:User logged in	user_id:123
```

#### Custom Template
```xml
<format>
  @type template
  template timestamp=${timestamp},tag=${tag},message=${message}
</format>
```
Output:
```
timestamp=2026-04-14T14:30:22+0700,tag=myapp.info,message=User logged in
```

---

## 3. Full Production Config

### Complete `fluent.conf` Example

```xml
# System configuration
<system>
  workers 2
  root_dir /var/log/fluentd
  rpc_endpoint 127.0.0.1:24444
  log_level info
</system>

# ============================================
# Source: Forward input cho applications
# ============================================
<source>
  @type forward
  port 24224
  bind 0.0.0.0

  <security>
    self_hostname fluentd-server
    shared_key fluentd_shared_secret
  </security>
</source>

# ============================================
# Source: Monitor agent
# ============================================
<source>
  @type monitor_agent
  bind 0.0.0.0
  port 24220
  tag monitor.fluentd
</source>

# ============================================
# Label: Fluentd internal logs
# ============================================
<label @FLUENT_LOG>
  <match fluent.**>
    @type file
    path /var/log/fluentd/fluentd.%Y%m%d.log
    <buffer>
      flush_interval 10s
    </buffer>
  </match>
</label>

# ============================================
# Output: Application logs - Info level
# ============================================
<match myapp.info.**>
  @type file
  path /var/log/fluentd/apps/info/myapp.%Y%m%d_%H.log

  <buffer time,tag>
    @type file
    path /var/log/fluentd/buffer/info.*_buffer
    timekey 3600
    timekey_wait 10
    flush_mode interval
    flush_interval 60s
    chunk_limit_size 100m
    total_limit_size 20g
    overflow_action block
  </buffer>

  <format>
    @type json
  </format>

  <inject>
    time_key @timestamp
    time_format %Y-%m-%dT%H:%M:%S%z
    tag_key @tag
  </inject>
</match>

# ============================================
# Output: Application logs - Error level
# ============================================
<match myapp.error.**>
  @type file
  path /var/log/fluentd/apps/error/myapp.%Y%m%d_%H%M.log

  <buffer time,tag>
    @type file
    path /var/log/fluentd/buffer/error.*_buffer
    timekey 1800          # Rotate mỗi 30 phút
    timekey_wait 5
    flush_mode interval
    flush_interval 5s     # Flush nhanh hơn cho errors
    chunk_limit_size 50m
    total_limit_size 10g
    overflow_action block
  </buffer>

  <format>
    @type json
  </format>

  <inject>
    time_key @timestamp
    time_format %Y-%m-%dT%H:%M:%S%z
    tag_key @tag
  </inject>
</match>

# ============================================
# Output: Application logs - Debug level
# ============================================
<match myapp.debug.**>
  @type file
  path /var/log/fluentd/apps/debug/myapp.%Y%m%d.log

  <buffer time,tag>
    @type file
    path /var/log/fluentd/buffer/debug.*_buffer
    timekey 86400         # Rotate mỗi ngày
    timekey_wait 60
    flush_mode interval
    flush_interval 120s
    chunk_limit_size 200m
    total_limit_size 50g
    overflow_action throw
  </buffer>

  <format>
    @type json
  </format>
</match>

# ============================================
# Output: API/Access logs
# ============================================
<match api.access.**>
  @type file
  path /var/log/fluentd/api/access.%Y%m%d_%H.log

  <buffer time,tag>
    @type file
    path /var/log/fluentd/buffer/api.*_buffer
    timekey 3600
    timekey_wait 10
    flush_mode interval
    flush_interval 30s
    chunk_limit_size 100m
    total_limit_size 30g
    overflow_action block
  </buffer>

  <format>
    @type json
  </format>

  <inject>
    time_key @timestamp
    time_format %Y-%m-%dT%H:%M:%S%z
  </inject>
</match>

# ============================================
# Output: Catch-all (fallback)
# ============================================
<match **>
  @type file
  path /var/log/fluentd/unknown/unknown.%Y%m%d.log

  <buffer>
    @type file
    path /var/log/fluentd/buffer/unknown.*_buffer
    flush_interval 300s
    chunk_limit_size 50m
    total_limit_size 5g
    overflow_action throw
  </buffer>

  <format>
    @type json
  </format>
</match>
```

---

## 4. Client Implementation

### 4.1. Go Client (Recommended for this project)

#### Installation
```bash
go get github.com/fluent/fluent-logger-golang/fluent
```

#### Basic Usage
```go
package main

import (
    "github.com/fluent/fluent-logger-golang/fluent"
    "time"
)

func main() {
    // Create Fluentd logger
    logger, err := fluent.New(fluent.Config{
        FluentHost: "localhost",
        FluentPort: 24224,
        // Async: true,  // Send asynchronously
    })
    if err != nil {
        panic(err)
    }
    defer logger.Close()

    // Post info log
    err = logger.Post("myapp.info.login", map[string]interface{}{
        "user_id":    12345,
        "username":   "john_doe",
        "ip_address": "192.168.1.100",
        "action":     "login",
        "status":     "success",
    })
    if err != nil {
        panic(err)
    }

    // Post error log
    err = logger.Post("myapp.error.database", map[string]interface{}{
        "error":      "Connection timeout",
        "code":       "DB_TIMEOUT",
        "retry":      3,
        "query":      "SELECT * FROM users",
        "duration_ms": 5000,
    })
    if err != nil {
        panic(err)
    }

    // Post with timestamp
    err = logger.PostWithTime("myapp.info.payment", map[string]interface{}{
        "order_id":  "ORD-12345",
        "amount":    99.99,
        "currency":  "USD",
        "method":    "credit_card",
    }, time.Now())
}
```

#### Structured Logger Wrapper
```go
package logger

import (
    "github.com/fluent/fluent-logger-golang/fluent"
)

type Logger struct {
    fluent *fluent.Fluent
    tag    string
}

func New(host string, port int, tag string) (*Logger, error) {
    f, err := fluent.New(fluent.Config{
        FluentHost: host,
        FluentPort: port,
    })
    if err != nil {
        return nil, err
    }

    return &Logger{
        fluent: f,
        tag:    tag,
    }, nil
}

func (l *Logger) Info(level string, data map[string]interface{}) error {
    return l.fluent.Post(l.tag+".info."+level, data)
}

func (l *Logger) Error(level string, data map[string]interface{}) error {
    return l.fluent.Post(l.tag+".error."+level, data)
}

func (l *Logger) Debug(level string, data map[string]interface{}) error {
    return l.fluent.Post(l.tag+".debug."+level, data)
}

func (l *Logger) Close() error {
    return l.fluent.Close()
}

// Usage:
// log, _ := logger.New("localhost", 24224, "myapp")
// log.Info("login", map[string]interface{}{"user_id": 123})
// log.Error("database", map[string]interface{}{"error": "timeout"})
```

### 4.2. Ruby Client

```ruby
require 'fluent-logger'

# Create logger
logger = Fluent::Logger::FluentLogger.new(
  'localhost',
  port: 24224,
  tag: 'myapp'
)

# Post log
logger.post('info.login', {
  user_id: 12345,
  username: 'john_doe',
  action: 'login',
  status: 'success'
})

# Post error
logger.post('error.database', {
  error: 'Connection timeout',
  code: 'DB_TIMEOUT',
  retry: 3
})
```

### 4.3. Python Client

```python
from fluent import sender
from fluent import event

# Setup sender
sender.setup('myapp', host='localhost', port=24224)

# Send event
event.Event('info.login', {
    'user_id': 12345,
    'username': 'john_doe',
    'action': 'login',
    'status': 'success'
})

# Send error
event.Event('error.database', {
    'error': 'Connection timeout',
    'code': 'DB_TIMEOUT',
    'retry': 3
})
```

### 4.4. JavaScript/Node.js Client

```javascript
const fluentLogger = require('fluent-logger');

// Configure sender
fluentLogger.configure('myapp', {
  host: 'localhost',
  port: 24224,
  timeout: 5.0,
});

// Emit log
fluentLogger.emit('info.login', {
  user_id: 12345,
  username: 'john_doe',
  action: 'login',
  status: 'success'
});

// Emit error
fluentLogger.emit('error.database', {
  error: 'Connection timeout',
  code: 'DB_TIMEOUT',
  retry: 3
});
```

---

## 5. File Structure & Rotation

### 5.1. Directory Structure

```
/var/log/fluentd/
├── buffer/                                    # Buffer files
│   ├── info.*_buffer                          # Info logs buffer
│   ├── error.*_buffer                         # Error logs buffer
│   ├── debug.*_buffer                         # Debug logs buffer
│   └── unknown.*_buffer                       # Unknown logs buffer
├── apps/
│   ├── info/
│   │   ├── myapp.20260414_10.log             # 10:00 - 10:59
│   │   ├── myapp.20260414_11.log             # 11:00 - 11:59
│   │   └── myapp.20260414_12.log             # 12:00 - 12:59
│   ├── error/
│   │   ├── myapp.20260414_1015.log           # 10:15 - 10:30
│   │   ├── myapp.20260414_1030.log           # 10:30 - 10:45
│   │   └── myapp.20260414_1045.log           # 10:45 - 11:00
│   └── debug/
│       ├── myapp.20260414.log                # Full day
│       └── myapp.20260413.log                # Previous day
├── api/
│   └── access/
│       ├── api.20260414_10.log
│       └── api.20260414_11.log
├── unknown/
│   └── unknown.20260414.log
└── fluentd.20260414.log                       # Fluentd internal logs
```

### 5.2. Rotation Strategies

#### Time-based Rotation
```xml
<buffer time,tag>
  timekey 3600              # Rotate mỗi giờ
  timekey_wait 10           # Đợi 10s cho late data
</buffer>
```
**File naming:** `app.%Y%m%d_%H.log`

#### Size-based Rotation (Tự động)
```xml
<buffer>
  chunk_limit_size 100m     # Tự rotate khi chunk đạt 100MB
</buffer>
```

#### Combined Time + Size Rotation
```xml
<buffer time,tag>
  timekey 3600              # Rotate mỗi giờ
  chunk_limit_size 100m     # HOẶC khi đạt 100MB
</buffer>
```

### 5.3. Path Placeholders

| Placeholder | Description | Example |
|-------------|-------------|---------|
| `${tag}` | Tag của message | `myapp.info.login` |
| `#{tag}` | Same as `${tag}` | `myapp.info.login` |
| `%Y%m%d` | Date (YYYYMMDD) | `20260414` |
| `%H%M%S` | Time (HHMMSS) | `143022` |
| `%Y%m%d_%H` | Date + Hour | `20260414_14` |
| `${hostname}` | Hostname | `server-01` |

**Examples:**
```
/path/to/${tag}.%Y%m%d.log
# → /path/to/myapp.info.login.20260414.log

/path/to/app.%Y%m%d_%H%M.log
# → /path/to/app.20260414_1430.log

/path/to/${hostname}.log
# → /path/to/server-01.log
```

---

## 6. Docker Setup

### 6.1. docker-compose.yml

```yaml
version: '3.8'

services:
  fluentd:
    build:
      context: ./fluentd
      dockerfile: Dockerfile
    container_name: fluentd-server
    volumes:
      # Config directory
      - ./fluentd/fluent.conf:/fluentd/etc/fluent.conf:ro

      # Log directories (QUAN TRỌNG)
      - ./logs/fluentd:/var/log/fluentd
      - ./logs/apps:/var/log/fluentd/apps
      - ./logs/api:/var/log/fluentd/api
      - ./logs/buffer:/var/log/fluentd/buffer

      # Buffer directory persistence
      - ./logs/buffer:/var/log/fluentd/buffer

    ports:
      - "24224:24224"   # Forward input
      - "24220:24220"   # Monitor agent

    environment:
      - NUM_WORKERS=2
      - FLUENT_CONF=fluent.conf

    restart: unless-stopped

    # Fluentd user permissions
    user: "fluentd"

    networks:
      - logging

networks:
  logging:
    driver: bridge
```

### 6.2. Dockerfile

```dockerfile
FROM fluent/fluentd:v1.17-1

# Install additional plugins
RUN fluent-gem install fluent-plugin-elasticsearch

# Setup directories
RUN mkdir -p /var/log/fluentd/{apps,api,buffer,unknown}

# Set permissions
RUN chown -R fluentd:fluentd /var/log/fluentd

USER fluentd

WORKDIR /home/fluentd

ENV FLUENT_CONF="fluent.conf"

CMD ["fluentd", "-c", "/fluentd/etc/fluent.conf", "-p", "/fluentd/plugins"]
```

### 6.3. Local Directory Structure

```
.
├── docker-compose.yml
├── fluentd/
│   ├── Dockerfile
│   └── fluent.conf
└── logs/
    ├── fluentd/          # Fluentd internal logs
    ├── apps/             # Application logs
    │   ├── info/
    │   ├── error/
    │   └── debug/
    ├── api/              # API logs
    │   └── access/
    └── buffer/           # Buffer files
```

### 6.4. Running Fluentd

```bash
# Start Fluentd
docker-compose up -d fluentd

# View logs
docker-compose logs -f fluentd

# Check status
curl http://localhost:24220/api/plugins.json | jq

# Stop Fluentd
docker-compose down fluentd

# Graceful shutdown
docker-compose stop fluentd
```

---

## 7. Monitoring & Troubleshooting

### 7.1. Monitor Buffer Status

```bash
# Get all plugins status
curl http://localhost:24220/api/plugins.json | jq '.[] | select(.type == "file") | {
  plugin_id: .plugin_id,
  buffer_queue_length: .buffer_queue_length,
  buffer_total_queued_size: .buffer_total_queued_size,
  retry_count: .retry_count
}'

# Monitor specific output
curl http://localhost:24220/api/plugins.json | jq '.[] | select(.plugin_id | contains("myapp"))'

# Get buffer info
curl http://localhost:24220/api/buffer_queue_length.json
```

### 7.2. Check Log Files

```bash
# View real-time logs
tail -f /var/log/fluentd/apps/info/myapp.*.log

# Search for errors
grep -i "error" /var/log/fluentd/apps/error/*.log

# Count records per file
wc -l /var/log/fluentd/apps/info/*.log

# Check buffer files
ls -lh /var/log/fluentd/buffer/
```

### 7.3. Common Issues & Solutions

#### Issue 1: Logs not appearing
**Symptoms:** No log files created

**Solutions:**
1. Check Fluentd is running:
   ```bash
   docker-compose ps fluentd
   docker-compose logs fluentd
   ```

2. Verify config syntax:
   ```bash
   docker-compose exec fluentd fluentd --dry-run -c /fluentd/etc/fluent.conf
   ```

3. Check tag matching:
   ```bash
   # Tag phải khớp với match pattern
   # Post: "myapp.info.login" → Match: "myapp.info.**" ✅
   # Post: "app.info.login"  → Match: "myapp.info.**" ❌
   ```

#### Issue 2: Buffer growing continuously
**Symptoms:** Buffer files keep growing

**Solutions:**
1. Check if output files are writable:
   ```bash
   ls -la /var/log/fluentd/apps/
   ```

2. Check disk space:
   ```bash
   df -h /var/log/fluentd/
   ```

3. Reduce flush interval:
   ```xml
   <buffer>
     flush_interval 30s   # Giảm từ 60s xuống 30s
   </buffer>
   ```

#### Issue 3: Permission denied
**Symptoms:** `Permission denied @ rb_sysopen - /var/log/fluentd/...`

**Solutions:**
1. Fix permissions:
   ```bash
   sudo chown -R fluentd:fluentd /var/log/fluentd/
   sudo chmod -R 755 /var/log/fluentd/
   ```

2. Update docker-compose.yml:
   ```yaml
   user: "fluentd"
   ```

#### Issue 4: Data loss on restart
**Symptoms:** Missing logs after Fluentd restart

**Solutions:**
1. Enable flush at shutdown:
   ```xml
   <buffer>
     flush_at_shutdown true
   </buffer>
   ```

2. Use file buffer (not memory):
   ```xml
   <buffer>
     @type file
     path /var/log/fluentd/buffer/app.*_buffer
   </buffer>
   ```

3. Persist buffer directory:
   ```yaml
   volumes:
     - ./logs/buffer:/var/log/fluentd/buffer
   ```

---

## 8. Best Practices

### 8.1. Tag Naming Convention

```ruby
# Good: Structured, hierarchical
"myapp.info.login"
"myapp.error.database"
"myapp.warn.payment"
"api.access.v1.users"
"api.access.v2.products"

# Bad: Flat, unclear
"login"
"app_log"
"database_error"
```

**Recommend structure:** `{app}.{level}.{component}`

### 8.2. Log Levels

| Level | Use Case | Flush Interval | Rotation |
|-------|----------|----------------|----------|
| **Error** | Critical errors | 5s | 30 min |
| **Warn** | Warnings | 30s | 1 hour |
| **Info** | Normal operations | 60s | 1 hour |
| **Debug** | Debugging (dev only) | 120s | 1 day |

### 8.3. Buffer Configuration Guidelines

| Scenario | `chunk_limit_size` | `total_limit_size` | `flush_interval` |
|----------|-------------------|-------------------|------------------|
| **High volume** | 500MB | 100GB | 30s |
| **Normal** | 100MB | 50GB | 60s |
| **Low volume** | 50MB | 20GB | 120s |
| **Real-time** | 50MB | 10GB | 5s |

### 8.4. Disk Space Planning

**Formula:**
```
Required Space = total_limit_size + Buffer Space + Daily Logs

Example:
- total_limit_size: 50GB
- Buffer space: 10GB
- Daily logs: ~5GB/day
- Retention: 7 days

Total = 50 + 10 + (5 * 7) = 95GB
```

### 8.5. Monitoring Setup

```bash
# Create monitoring script
cat > /usr/local/bin/check-fluentd-buffer.sh << 'EOF'
#!/bin/bash
THRESHOLD=100
BUFFER_SIZE=$(curl -s http://localhost:24220/api/buffer_queue_length.json | jq '.buffer_queue_length')

if [ "$BUFFER_SIZE" -gt "$THRESHOLD" ]; then
  echo "WARNING: Buffer queue length is $BUFFER_SIZE"
  # Send alert
fi
EOF

chmod +x /usr/local/bin/check-fluentd-buffer.sh

# Add to crontab
echo "*/5 * * * * /usr/local/bin/check-fluentd-buffer.sh" | crontab -
```

### 8.6. Log Rotation & Cleanup

```bash
# Create cleanup script
cat > /usr/local/bin/cleanup-old-logs.sh << 'EOF'
#!/bin/bash
# Delete logs older than 7 days
find /var/log/fluentd/apps -name "*.log" -mtime +7 -delete

# Compress logs older than 3 days
find /var/log/fluentd/apps -name "*.log" -mtime +3 -exec gzip {} \;
EOF

chmod +x /usr/local/bin/cleanup-old-logs.sh

# Add to crontab (run daily at 2 AM)
echo "0 2 * * * /usr/local/bin/cleanup-old-logs.sh" | crontab -
```

---

## Quick Reference

### Minimum Viable Config
```xml
<source>
  @type forward
  port 24224
</source>

<match myapp.**>
  @type file
  path /var/log/fluentd/myapp.%Y%m%d.log
  <buffer>
    flush_interval 60s
  </buffer>
</match>
```

### Go Client Quick Start
```go
logger, _ := fluent.New(fluent.Config{
    FluentHost: "localhost",
    FluentPort: 24224,
})
logger.Post("myapp.info", map[string]interface{}{
    "message": "Hello, World!",
})
logger.Close()
```

### Docker Quick Start
```yaml
services:
  fluentd:
    image: fluent/fluentd:v1.17-1
    volumes:
      - ./fluent.conf:/fluentd/etc/fluent.conf:ro
      - ./logs:/var/log/fluentd
    ports:
      - "24224:24224"
```

---

## References

- [Fluentd Official Documentation](https://docs.fluentd.org/)
- [File Output Plugin](https://docs.fluentd.org/output/file)
- [Buffer Section Configuration](https://docs.fluentd.org/configuration/buffer-section)
- [Fluent Logger Go](https://github.com/fluent/fluent-logger-golang)
