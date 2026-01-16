# Configuration Guide

Complete configuration reference for the Go Backend Task Management API.

## Table of Contents

- [Environment Variables](#environment-variables)
- [Server Configuration](#server-configuration)
- [Cache Configuration](#cache-configuration)
- [Persistence Configuration](#persistence-configuration)
- [Logging Configuration](#logging-configuration)
- [Validation Configuration](#validation-configuration)
- [Default Values](#default-values)

---

## Environment Variables

### PORT

**Description:** HTTP server port

**Type:** String (numeric)

**Default:** `8080`

**Example:**
```bash
PORT=3000 ./go-backend
```

**Valid Values:** Any valid port number (1-65535)

**Recommended:** Use ports above 1024 to avoid requiring root privileges

---

### DATA_FILE

**Description:** Path to the JSON file for data persistence

**Type:** String (file path)

**Default:** `data.json`

**Example:**
```bash
DATA_FILE=/var/lib/go-backend/data.json ./go-backend
```

**Notes:**
- Can be absolute or relative path
- Directory must exist and be writable
- Backup file will be created with `.backup` suffix
- Temporary file during save uses `.tmp` suffix

**Recommended Paths:**
- Development: `./data.json` (current directory)
- Production: `/var/lib/go-backend/data.json` or `/data/data.json`

---

## Server Configuration

### Default Configuration

The server uses Go's standard `net/http` package with default settings.

**Current Settings:**
```go
const defaultPort = "8080"
```

### Server Behavior

- **Read Timeout:** Not configured (uses Go defaults)
- **Write Timeout:** Not configured (uses Go defaults)
- **Max Header Bytes:** Not configured (uses Go defaults)
- **Keep-Alive:** Enabled by default

### CORS Settings

**Current Configuration:**
```go
Access-Control-Allow-Origin: *
Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS
Access-Control-Allow-Headers: Content-Type, Authorization
```

**Note:** Currently allows all origins (`*`). For production, consider restricting to specific domains.

---

## Cache Configuration

### Cache Settings

**Location:** `go-backend/cache.go`

**Constants:**
```go
const (
    DefaultCacheTTL  = 5 * time.Minute  // Cache entry lifetime
    CleanupInterval  = 1 * time.Minute  // Background cleanup frequency
)
```

### Cache Keys

**Predefined Keys:**
```go
const (
    CacheKeyUsers        = "users:all"
    CacheKeyUserPrefix   = "user:"
    CacheKeyTasksPrefix  = "tasks:"
    CacheKeyStats        = "stats"
)
```

### Configuring Cache TTL

To change the cache TTL, modify in `main.go`:

```go
// Current:
InitializeCache(DefaultCacheTTL)

// Custom TTL:
InitializeCache(10 * time.Minute)
```

### Cache Behavior

- **Max Entries:** Unlimited (constrained only by available memory)
- **Eviction Policy:** TTL-based expiration only
- **Thread Safety:** Yes (uses sync.RWMutex)
- **Persistence:** No (in-memory only)

### Cache Invalidation Rules

| Operation | Invalidated Keys |
|-----------|-----------------|
| Create User | `users:all` |
| Create Task | `tasks:*` (all task caches), `stats` |
| Update Task | `tasks:*` (all task caches), `stats` |

### Memory Considerations

**Estimated Memory per Entry:**
- User cache entry: ~200-500 bytes
- Task list cache entry: ~500-2000 bytes (depending on task count)
- Stats cache entry: ~100-200 bytes

**Recommendation:** For large datasets (>10,000 users/tasks), consider implementing:
- Max cache size limit
- LRU eviction policy
- Selective caching (only frequently accessed data)

---

## Persistence Configuration

### Persistence Settings

**Location:** `go-backend/persistence.go`

**Constants:**
```go
const (
    DataFileName     = "data.json"
    BackupFileName   = "data.backup.json"
    FilePermissions  = 0644                  // rw-r--r--
    SaveDebounceTime = 500 * time.Millisecond
)
```

### Save Behavior

**Debouncing:**
- Multiple save requests within 500ms are consolidated into one save
- Prevents excessive disk I/O during rapid updates

**Asynchronous Saving:**
- Save operations run in background goroutines
- Non-blocking for API requests
- Save queue buffer size: 100 requests

**Backup Strategy:**
- Previous data file is backed up before each save
- Backup file: `<filename>.backup`
- Both primary and backup files are validated on load

### File Format

**Structure:**
```json
{
  "users": [...],
  "tasks": [...],
  "nextUserId": 4,
  "nextTaskId": 4,
  "savedAt": "2026-01-14T10:30:00Z"
}
```

**Fields:**
- `users`: Array of user objects
- `tasks`: Array of task objects
- `nextUserId`: Next available user ID
- `nextTaskId`: Next available task ID
- `savedAt`: Timestamp of last save (ISO 8601 format)

### Data Validation on Load

The system validates loaded data for:
1. **ID Uniqueness:** No duplicate user or task IDs
2. **ID Sequence:** nextUserID >= number of users
3. **Referential Integrity:** All task userIDs reference existing users
4. **JSON Structure:** Valid JSON format

**Fallback Behavior:**
```
1. Try to load from primary file (data.json)
2. If fails, try backup file (data.json.backup)
3. If both fail, use default in-memory data
4. Log warnings for any failures
```

### Configuring Save Debounce Time

To change the debounce interval, modify in `persistence.go`:

```go
// Current:
const SaveDebounceTime = 500 * time.Millisecond

// More frequent saves (less debouncing):
const SaveDebounceTime = 100 * time.Millisecond

// Less frequent saves (more debouncing):
const SaveDebounceTime = 2 * time.Second
```

---

## Logging Configuration

### Log Format

**Standard Request Log:**
```
method=<METHOD> path=<PATH> status=<CODE> duration=<TIME> size=<BYTES> remote=<IP>
```

**Example:**
```
method=GET path=/api/users status=200 duration=2.5ms size=156 remote=127.0.0.1:58392
```

### Log Levels

**Current Implementation:**
- All logs use Go's standard `log` package
- All logs go to stdout
- Log level: INFO (all requests logged)

**Log Categories:**
1. **Request Logs:** Every HTTP request
2. **System Logs:** Server startup, cache/persistence initialization
3. **Error Logs:** File I/O errors, validation errors
4. **Warning Logs:** Data loading failures, save errors

### Configuring Logging

**To disable health check logging** (reduce noise):

Modify `middleware.go`:
```go
func LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Skip health check logs
        if r.URL.Path == "/health" {
            next.ServeHTTP(w, r)
            return
        }
        // ... rest of logging code
    })
}
```

**To add structured logging:**

Consider using a logging library like `logrus` or `zap`:
```go
import "github.com/sirupsen/logrus"

logrus.WithFields(logrus.Fields{
    "method": r.Method,
    "path": r.URL.Path,
    "status": wrapped.statusCode,
}).Info("Request completed")
```

---

## Validation Configuration

### Validation Settings

**Location:** `go-backend/validation.go`

**Constants:**
```go
type ValidationConfig struct {
    MinNameLength    int  // Default: 2
    MaxNameLength    int  // Default: 100
    MinTitleLength   int  // Default: 3
    MaxTitleLength   int  // Default: 200
    StrictEmailCheck bool // Default: true
    BusinessRules    bool // Default: false
}
```

### Current Validation Rules

**User Validation:**
| Field | Rule | Value |
|-------|------|-------|
| name | Min length | 2 characters |
| name | Max length | 100 characters |
| name | Restricted | Cannot be "system", "admin", "root" |
| email | Format | Must match email regex |
| email | Uniqueness | Must be unique |
| role | Allowed values | developer, designer, manager, admin |

**Task Validation:**
| Field | Rule | Value |
|-------|------|-------|
| title | Min length | 3 characters |
| title | Max length | 200 characters |
| title | Uniqueness | Cannot duplicate for same user |
| status | Allowed values | pending, in-progress, completed |
| userId | Existence | User must exist |

### Business Rules

**Current Business Rules:**

1. **Admin Email Domain** (disabled by default):
   - Admin users must have `@company.com` email
   - Enable by setting `ValidationConfig.BusinessRules = true`

2. **Manager Task Status** (enabled):
   - Managers cannot have tasks with "in-progress" status

3. **Duplicate Task Titles** (enabled):
   - Users cannot have multiple tasks with the same title

### Enabling/Disabling Business Rules

Modify in `handlers.go`:

```go
// Current: Business rules are always applied
if err := ValidateBusinessRules(user); err != nil {
    // ...
}

// To disable conditionally:
config := DefaultValidationConfig()
if config.BusinessRules {
    if err := ValidateBusinessRules(user); err != nil {
        // ...
    }
}
```

### Email Validation Pattern

**Current Regex:**
```go
var emailRegex = regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
```

**To use stricter validation:**
```go
// RFC 5322 compliant (more complex)
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9.!#$%&'*+/=?^_{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)
```

---

## Default Values

### Summary Table

| Configuration | Location | Default Value | Configurable Via |
|--------------|----------|---------------|------------------|
| Server Port | main.go | 8080 | PORT env var |
| Data File Path | main.go | data.json | DATA_FILE env var |
| Cache TTL | cache.go | 5 minutes | Code change |
| Cache Cleanup Interval | cache.go | 1 minute | Code change |
| Save Debounce Time | persistence.go | 500ms | Code change |
| File Permissions | persistence.go | 0644 | Code change |
| Min User Name Length | validation.go | 2 chars | Code change |
| Max User Name Length | validation.go | 100 chars | Code change |
| Min Task Title Length | validation.go | 3 chars | Code change |
| Max Task Title Length | validation.go | 200 chars | Code change |

### Default Data

**Location:** `go-backend/data.go`

**Default Users:**
```go
{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "developer"},
{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Role: "designer"},
{ID: 3, Name: "Bob Johnson", Email: "bob@example.com", Role: "manager"},
```

**Default Tasks:**
```go
{ID: 1, Title: "Implement authentication", Status: "pending", UserID: 1},
{ID: 2, Title: "Design user interface", Status: "in-progress", UserID: 2},
{ID: 3, Title: "Review code changes", Status: "completed", UserID: 3},
```

**To change default data:**

Modify the initialization in `data.go`:
```go
var store = &DataStore{
    users: []User{
        // Add your default users here
    },
    tasks: []Task{
        // Add your default tasks here
    },
    nextUserID: <next_id>,
    nextTaskID: <next_id>,
}
```

---

## Production Recommendations

### Security

1. **CORS:** Restrict allowed origins
   ```go
   w.Header().Set("Access-Control-Allow-Origin", "https://yourdomain.com")
   ```

2. **HTTPS:** Use TLS certificates
   ```go
   http.ListenAndServeTLS(":443", "cert.pem", "key.pem", nil)
   ```

3. **Rate Limiting:** Add rate limiting middleware

4. **Authentication:** Implement JWT or session-based auth

### Performance

1. **Cache Size Limit:** Implement max cache entries

2. **Connection Pooling:** Configure if using database

3. **Timeouts:** Set read/write timeouts
   ```go
   server := &http.Server{
       Addr:         ":8080",
       ReadTimeout:  10 * time.Second,
       WriteTimeout: 10 * time.Second,
   }
   ```

### Reliability

1. **Graceful Shutdown:** Handle SIGTERM/SIGINT
   ```go
   // Save data before exit
   pm.ForceSave()
   cache.Shutdown()
   ```

2. **Health Checks:** Enhanced health endpoint with dependencies

3. **Monitoring:** Add metrics collection

4. **Logging:** Use structured logging with log levels

### Data

1. **Backup Strategy:** Regular backups beyond `.backup` file

2. **Data Migration:** Version data format for schema changes

3. **Database:** Consider PostgreSQL/MySQL for production scale

---

## Example Configurations

### Development

```bash
# .env.development
PORT=8080
DATA_FILE=./dev-data.json
```

```bash
source .env.development
./go-backend
```

### Production

```bash
# .env.production
PORT=80
DATA_FILE=/var/lib/go-backend/production-data.json
```

```bash
source .env.production
./go-backend
```

### Docker

```dockerfile
FROM golang:1.21-alpine
WORKDIR /app
COPY . .
RUN go build -o go-backend

ENV PORT=8080
ENV DATA_FILE=/data/data.json

VOLUME ["/data"]
EXPOSE 8080

CMD ["./go-backend"]
```

```bash
docker run -p 8080:8080 -v $(pwd)/data:/data go-backend
```

---

## Troubleshooting

### Port Already in Use

**Error:** `bind: address already in use`

**Solution:**
```bash
# Find process using the port
lsof -i :8080

# Kill the process or use different port
PORT=3000 ./go-backend
```

### Permission Denied (Data File)

**Error:** `failed to write data file: permission denied`

**Solution:**
```bash
# Ensure directory is writable
chmod 755 /path/to/directory
chmod 644 /path/to/data.json
```

### Data File Corruption

**Error:** `failed to parse data file`

**Solution:**
1. Server automatically tries backup file
2. If both fail, uses default data
3. Manually restore from backup:
   ```bash
   cp data.json.backup data.json
   ```

### High Memory Usage

**Cause:** Large cache with many entries

**Solution:**
1. Reduce cache TTL
2. Implement cache size limit
3. Use selective caching
4. Monitor with `/api/cache/stats`
