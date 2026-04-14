# Fluentd Configuration Explanation - flutentmoon.conf

## Overview
Configuration này thiết lập Fluentd để collect logs từ applications và gửi tới Treasure Data (TD), với monitoring qua Mackerel.

---

## System Configuration (Lines 1-5)

```xml
<system>
  workers "#{ENV['NUM_WORKERS']}" # \ 1
  root_dir /var/log/td-agent
  rpc_endpoint 127.0.0.1:24444
</system>
```

| Parameter | Value | Description |
|-----------|-------|-------------|
| **workers** | `ENV['NUM_WORKERS']` | Số lượng worker processes (mặc định = 1 nếu không set) |
| **root_dir** | `/var/log/td-agent` | Thư mục chứa buffer files và internal logs |
| **rpc_endpoint** | `127.0.0.1:24444` | RPC endpoint để control/monitor Fluentd remotely |

---

## Input Sources

### 1. Forward Input (Lines 7-11)

```xml
<source>
  @type forward
  port 24224
</source>
```

- **Purpose**: Nhận logs từ Fluentd clients hoặc libraries (fluent-logger, fluentd gem)
- **Protocol**: Fluentd Forward Protocol
- **Port**: 24224 (port mặc định)

**Usage Example**:
```ruby
# Ruby client
require 'fluent-logger'
logger = Fluent::Logger::FluentLogger.new('localhost', port: 24224)
logger.post('td.prod.users', {user_id: 1, action: 'login'})
```

### 2. Monitor Agent (Lines 13-17)

```xml
<source>
  @type monitor_agent
  tag monitor.fluentd
</source>
```

- **Purpose**: Expose metrics về Fluentd internal state
- **Metrics available**:
  - Plugin status
  - Buffer queue length
  - Retry counts
  - Plugin configurations

**Access via**: `curl http://localhost:24220/api/plugins.json`

---

## Label: Fluentd Internal Logs (Lines 19-24)

```xml
<label @FLUENT_LOG>
  <match fluent.**>
    @type stdout
  </match>
</label>
```

- **Purpose**: Xử lý internal logs của chính Fluentd
- **Output**: stdout (được capture bởi Docker/container logging)
- **Tag pattern**: `fluent.**` (tất cả internal logs)

---

## Monitor Filter (Lines 26-37)

```xml
<filter monitor.fluentd>
  @type grep
  <regexp>
    key plugin_category
    pattern /output/
  </regexp>
  <regexp>
    key type
    pattern /tdlog/
  </regexp>
</filter>
```

**Purpose**: Filter metrics trước khi gửi tới Mackerel

| Condition | Value | Description |
|-----------|-------|-------------|
| `plugin_category` | `output` | Chỉ lấy output plugins |
| `type` | `tdlog` | Chỉ lấy tdlog plugin metrics |

**Result**: Chỉ metrics của tdlog output plugin được gửi tiếp

---

## Mackerel Output (Lines 39-47)

```xml
<match monitor.fluentd>
  @type mackerel
  api_key "#{ENV['MACKEREL_API_KEY']}"
  service fluentd
  remove_prefix
  metrics_name "fluentd.moon.#{ENV['TD_DB_NAME']}.${out_key}"
  out_keys retry_count,buffer_queue_length,buffer_available_buffer_space_ratios,buffer_total_queued_size
</match>
```

### Configuration

| Parameter | Value | Description |
|-----------|-------|-------------|
| **@type** | mackerel | Gửi metrics tới Mackerel monitoring service |
| **api_key** | ENV | Mackerel API key |
| **service** | fluentd | Service name trong Mackerel |
| **remove_prefix** | - | Remove prefix khỏi tag |
| **metrics_name** | pattern | Format metric name |

### Metrics Sent

| Metric | Description | Unit |
|--------|-------------|------|
| `retry_count` | Số lần retry khi gửi fail | count |
| `buffer_queue_length` | Số chunks đang trong queue | count |
| `buffer_available_buffer_space_ratios` | % buffer còn trống | ratio |
| `buffer_total_queued_size` | Tổng size queued data | bytes |

---

## Treasure Data Output (Lines 49-69)

### Match Pattern

```xml
<match td.*.*>
```

- **Pattern**: `td.*.*`
- **Matches**: Tags có format `td.{database}.{table}`
- **Examples**:
  - `td_prod.users` → database: `prod`, table: `users`
  - `td_analytics.events` → database: `analytics`, table: `events`

### Main Configuration

| Parameter | Value | Description |
|-----------|-------|-------------|
| **@id** | `td_output_#{ENV['HOSTNAME']}` | Unique ID cho plugin instance |
| **@type** | tdlog | Treasure Data output plugin |
| **apikey** | ENV['TD_API_KEY'] | Treasure Data API key |
| **endpoint** | https://api.treasuredata.co.jp | TD API endpoint |
| **auto_create_table** | false | Phải tạo table trước (không tự tạo) |
| **use_ssl** | true | Encrypt data khi gửi |

### Buffer Configuration (Quan trọng)

```xml
<buffer>
  @type file
  chunk_limit_size 256m
  flush_at_shutdown true
  flush_thread_count 8
  flush_interval 60s
  queue_limit_length 200
  retry_max_interval 60s
  retry_forever true
  overflow_action block
  total_limit_size 99GB
</buffer>
```

| Parameter | Value | Description | Impact |
|-----------|-------|-------------|--------|
| **@type** | file | Buffer trên disk | Không mất data khi crash |
| **chunk_limit_size** | 256MB | Max size mỗi chunk | Giới hạn memory usage |
| **flush_at_shutdown** | true | Flush khi shutdown | Đảm bảo data không mất |
| **flush_thread_count** | 8 | Số threads flush | Tăng throughput |
| **flush_interval** | 60s | Flush mỗi 60s | Delay tối đa 60s |
| **queue_limit_length** | 200 | Max chunks trong queue | Giới hạn memory |
| **retry_max_interval** | 60s | Max interval giữa retry | Exponential backoff |
| **retry_forever** | true | Retry mãi mãi | Không mất data khi TD down |
| **overflow_action** | block | Block input khi buffer đầy | Prevent memory overflow |
| **total_limit_size** | 99GB | Tổng buffer size limit | Giới hạn disk usage |

### Buffer Behavior Flow

```
┌────────────┐
│ Input Data │
└─────┬──────┘
      ▼
┌─────────────────────────────────────┐
│ Buffer Chunk (max 256MB each)      │
│ ┌───────────────────────────────┐  │
│ │ Queue (max 200 chunks)       │  │
│ │ Total: max 99GB              │  │
│ └───────────────────────────────┘  │
└──────────┬──────────────────────────┘
           │
           ▼ Flush Interval (60s)
           │
    ┌──────┴──────┐
    │ 8 Threads   │ ← flush_thread_count
    └──────┬──────┘
           ▼
    ┌──────────────┐
    │ Treasure Data│
    └──────────────┘
           │
           ▼ If failed
    ┌──────────────┐
    │ Retry Queue  │ ← retry_forever
    └──────────────┘
```

---

## Data Flow Summary

```
┌─────────────────────────────────────────────────────────────────┐
│                        Application Layer                        │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐        │
│  │   App 1  │  │   App 2  │  │   App 3  │  │   App N  │        │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘        │
└───────┼────────────┼────────────┼────────────┼────────────────┘
        │            │            │            │
        └────────────┴────────────┴────────────┘
                            │
                    Forward Protocol (port 24224)
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│                          Fluentd Core                           │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │                      Input Routing                       │  │
│  │  Tag: td.{database}.{table} OR monitor.fluentd          │  │
│  └──────────────────┬───────────────────────────────────────┘  │
│                     │                                           │
│         ┌───────────┴───────────┐                               │
│         ▼                       ▼                               │
│  ┌──────────────┐      ┌──────────────┐                         │
│  │ td.*.*       │      │ monitor.     │                         │
│  │              │      │ fluentd      │                         │
│  └──────┬───────┘      └──────┬───────┘                         │
│         │                      │                                 │
│         ▼                      ▼                                 │
│  ┌──────────────┐      ┌──────────────┐                         │
│  │ File Buffer  │      │ Grep Filter  │                         │
│  │ 99GB max     │      │ (output only)│                         │
│  │ 8 flushers   │      └──────┬───────┘                         │
│  └──────┬───────┘             │                                 │
│         │                     ▼                                 │
│         │              ┌──────────────┐                         │
│         │              │   Mackerel   │                         │
│         │              │ (Monitoring) │                         │
│         │              └──────────────┘                         │
│         │                                                        │
└─────────┼────────────────────────────────────────────────────────┘
          │
          ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Treasure Data Cloud                           │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐        │
│  │ Database │  │ Database │  │ Database │  │ Database │        │
│  │   prod   │  │ analytics│  │   logs   │  │  ...     │        │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘        │
└─────────────────────────────────────────────────────────────────┘
```

---

## Environment Variables Required

```bash
export NUM_WORKERS=1
export TD_API_KEY=your_treasuredata_api_key
export TD_DB_NAME=prod
export MACKEREL_API_KEY=your_mackerel_api_key
export HOSTNAME=fluentd-1
```

---

## Best Practices

### 1. Tag Naming Convention
```ruby
# Good
'td_prod.users'
'td_analytics.page_views'
'td_errors.api_errors'

# Avoid
'td.users' # Missing database
'app.users' # Wrong prefix
```

### 2. Monitor Buffer Usage
```bash
# Check buffer status
curl http://localhost:24220/api/plugins.json | jq '.[] | select(.type == "tdlog") | {buffer_queue_length, buffer_total_queued_size}'
```

### 3. Handle Buffer Overflow
- **overflow_action: block** → App sẽ chờ khi buffer đầy
- **Alternative**: `throw` → Reject data khi buffer đầy
- **Monitoring**: Set alert cho `buffer_queue_length` > 180

### 4. Backup Buffer Directory
```bash
# Backup buffer trước khi restart Fluentd
tar -czf buffer-backup-$(date +%Y%m%d).tar.gz /var/log/td-agent/buffer/
```

---

## Troubleshooting

### Issue: Logs not appearing in TD
1. Check Fluentd logs: `tail -f /var/log/td-agent/td-agent.log`
2. Verify tag format: Must match `td.*.*`
3. Check API key: `echo $TD_API_KEY`
4. Monitor buffer: `curl http://localhost:24220/api/plugins.json`

### Issue: Buffer growing continuously
1. Check TD connectivity: `curl https://api.treasuredata.co.jp`
2. Monitor retry count in Mackerel
3. Consider reducing `flush_interval` if latency is critical

### Issue: High memory usage
1. Reduce `chunk_limit_size`
2. Reduce `queue_limit_length`
3. Check `buffer_total_queued_size` metric

---

## References
- [Fluentd Documentation](https://docs.fluentd.org/)
- [TD Output Plugin](https://docs.fluentd.org/output/tdlog)
- [Buffer Section Configuration](https://docs.fluentd.org/configuration/buffer-section)
