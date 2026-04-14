# Fluentd Configuration Explained

## Tổng quan

File `fluentd/fluent.conf` có 2 phần chính:
1. **`<source>`** - Nhận log từ Go app
2. **`<match>`** - Ghi log ra file JSON

---

## Phần 1: Input (Source) - Nhận log

```conf
<source>
  @type forward
  port 24224
  bind 0.0.0.0
</source>
```

| Directive | Giải thích |
|-----------|------------|
| `@type forward` | Sử dụng **forward protocol** - giao thức chuẩn của Fluentd để nhận log từ client (như fluent-logger-golang) |
| `port 24224` | Lắng nghe trên port 24224 (port mặc định của Fluentd) |
| `bind 0.0.0.0` | Accept kết nối từ tất cả IP (không chỉ localhost) |

**Cách hoạt động:**
```
Go App → fluent-logger-golang → TCP :24224 → Fluentd
```

---

## Phần 2: Output (Match) - Ghi log ra file

```conf
<match **>
  @type file
  path /fluentd/log/app
  ...
</match>
```

| Directive | Giải thích |
|-----------|------------|
| `<match **>` | Match **tất cả** tags (`**` là wildcard) |
| `@type file` | Sử dụng **file output plugin** để ghi ra file |
| `path /fluentd/log/app` | Đường dẫn file output (trong container) |

**File naming pattern:**
```
/fluentd/log/app.YYYYMMDD_ID.log
Ví dụ: app.20260413_0.log, app.20260413_1.log
```

---

## Phần 3: Buffer - Quản lý bộ nhớ đệm

```conf
<buffer>
  @type file
  path /fluentd/buffer
  flush_mode interval
  flush_interval 5s
</buffer>
```

| Directive | Giải thích |
|-----------|------------|
| `@type file` | Dùng **file buffer** (lưu xuống disk) thay vì memory buffer |
| `path /fluentd/buffer` | Nơi lưu buffer file (trong container) |
| `flush_mode interval` | Flush theo **thời gian** (không phải theo số lượng) |
| `flush_interval 5s` | **Mỗi 5 giây** sẽ ghi data từ buffer ra file |

**Tại sao cần buffer?**
- Fluentd không ghi từng log một (chậm)
- Thư好多̉ng gom nhiều log lại, rồi ghi 1 lần (nhanh)
- File buffer đảm bảo không mất data nếu container crash

**Flow của buffer:**
```
Log nhận vào → Buffer (memory) → File buffer (disk) → Flush → Output file
                      ↑                               ↓
                   Mỗi 5s                        Ghi 1 lần
```

---

## Phần 4: Format - Định dạng output

```conf
<format>
  @type json
</format>
```

| Directive | Giải thích |
|-----------|------------|
| `@type json` | Ghi log dưới dạng **JSON** (mỗi dòng 1 JSON object) |

**Ví dụ output trong file:**
```json
{"time":"2026-04-13T23:36:34+07:00","message":"hello","level":"info"}
{"time":"2026-04-13T23:36:39+07:00","message":"test","level":"debug"}
```

---

## Data Flow Hoàn Chỉnh

```
┌──────────────────────────────────────────────────────────────┐
│  Go App                                                       │
│  fluent.Post("app.log", {message, level, time})              │
└────────────────────┬─────────────────────────────────────────┘
                     │ TCP Forward Protocol
                     ▼
┌──────────────────────────────────────────────────────────────┐
│  Fluentd Container                                            │
│                                                               │
│  <source>                                                    │
│    @type forward  → Nhận log trên port 24224                 │
│         ↓                                                     │
│    Buffer (file) → Gom log trong 5s                          │
│         ↓                                                     │
│  <match **>                                                  │
│    @type file   → Ghi ra /fluentd/log/app.YYYYMMDD_ID.log   │
│    @type json   → Format JSON mỗi dòng                       │
└────────────────────┬─────────────────────────────────────────┘
                     │ Docker Volume Mount
                     ▼
┌──────────────────────────────────────────────────────────────┐
│  Host Machine                                                 │
│  ./logs/app.20260413_0.log  ← File JSON thực tế             │
└──────────────────────────────────────────────────────────────┘
```

---

## Tham số Khác Có Thể Thêm

```conf
<source>
  @type forward
  port 24224
  bind 0.0.0.0
  <transport>
    cert_path /path/to/cert    # TLS encryption
  </transport>
</source>

<match **>
  @type file
  path /fluentd/log/app
  <buffer>
    @type file
    path /fluentd/buffer
    flush_mode interval
    flush_interval 5s
    chunk_limit_size 5M        # Max size mỗi buffer chunk
    total_limit_size 20G       # Max total buffer size
  </buffer>
  <format>
    @type json
  </format>
</match>
```

---

## Các Output Plugin Khác Đối Với `<match>`

| Plugin | Giải thích |
|--------|------------|
| `@type copy` | Copy data đến nhiều output cùng lúc |
| `@type stdout` | In ra console (để debug) |
| `@type s3` | Upload lên AWS S3 |
| `@type elasticsearch` | Gửi tới Elasticsearch |
| `@type kafka` | Gửi tới Kafka |

---

## Debugging Fluentd Configuration

### Kiểm tra syntax
```bash
docker-compose run --rm fluentd fluentd --dry-run -c /fluentd/etc/fluent.conf
```

### Xem log của Fluentd
```bash
docker-compose logs -f fluentd
```

### Test connection từ Go app
```bash
telnet localhost 24224
```

---

## Tài Liệu Tham Khảo

- [Fluentd Input Plugin: Forward](https://docs.fluentd.org/input/forward)
- [Fluentd Output Plugin: File](https://docs.fluentd.org/output/file)
- [Fluentd Buffering Guide](https://docs.fluentd.org/buffer)
- [Fluentd Formatter Guide](https://docs.fluentd.org/formatter)
