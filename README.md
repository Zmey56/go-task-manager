# Go Backend - Task Management API

A RESTful API server for task and user management, built with Go's standard library.

## Features

- **User Management**: Create and retrieve users with role-based access
- **Task Management**: Create, read, and update tasks with status tracking
- **Filtering**: Query tasks by status and user assignment
- **Statistics**: Get real-time statistics on users and tasks
- **Caching**: In-memory caching with TTL (5 minutes) for improved performance
- **Persistence**: File-based data persistence with automatic backups
- **Logging**: Request logging middleware with detailed metrics
- **Validation**: Comprehensive input validation with business rules

## Quick Start

### Prerequisites

- Go 1.19 or higher

### Installation

```bash
cd go-backend
go build
```

### Running the Server

```bash
# Run with default settings (port 8080, data.json)
./go-backend

# Or run directly with go
go run .

# Custom port and data file
PORT=3000 DATA_FILE=/path/to/data.json ./go-backend
```

### Environment Variables

| Variable    | Description                   | Default     |
| ----------- | ----------------------------- | ----------- |
| `PORT`      | HTTP server port              | `8080`      |
| `DATA_FILE` | Path to data persistence file | `data.json` |

## API Endpoints

### Health Check

#### GET /health

Check if the server is running.

**Response:**

```json
{
    "status": "ok",
    "message": "Go backend is running"
}
```

### Users

#### GET /api/users

Retrieve all users.

**Response:**

```json
{
    "users": [
        {
            "id": 1,
            "name": "John Doe",
            "email": "john@example.com",
            "role": "developer"
        }
    ],
    "count": 1
}
```

#### POST /api/users

Create a new user.

**Request Body:**

```json
{
    "name": "Jane Smith",
    "email": "jane@example.com",
    "role": "designer"
}
```

**Validation Rules:**

- `name`: Required, 2-100 characters
- `email`: Required, valid email format
- `role`: Required, must be one of: `developer`, `designer`, `manager`, `admin`

**Response (201 Created):**

```json
{
    "id": 4,
    "name": "Jane Smith",
    "email": "jane@example.com",
    "role": "designer"
}
```

#### GET /api/users/:id

Retrieve a specific user by ID.

**Response:**

```json
{
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "role": "developer"
}
```

**Error (404 Not Found):**

```
User not found
```

### Tasks

#### GET /api/tasks

Retrieve all tasks with optional filtering.

**Query Parameters:**

- `status` (optional): Filter by status (`pending`, `in-progress`, `completed`)
- `userId` (optional): Filter by user ID

**Examples:**

```bash
# Get all tasks
curl http://localhost:8080/api/tasks

# Get pending tasks
curl http://localhost:8080/api/tasks?status=pending

# Get tasks for user 1
curl http://localhost:8080/api/tasks?userId=1

# Get pending tasks for user 1
curl http://localhost:8080/api/tasks?status=pending&userId=1
```

**Response:**

```json
{
    "tasks": [
        {
            "id": 1,
            "title": "Implement authentication",
            "status": "pending",
            "userId": 1
        }
    ],
    "count": 1
}
```

#### POST /api/tasks

Create a new task.

**Request Body:**

```json
{
    "title": "Design new feature",
    "status": "pending",
    "userId": 1
}
```

**Validation Rules:**

- `title`: Required, 3-200 characters
- `status`: Required, must be one of: `pending`, `in-progress`, `completed`
- `userId`: Required, must reference an existing user

**Response (201 Created):**

```json
{
    "id": 4,
    "title": "Design new feature",
    "status": "pending",
    "userId": 1
}
```

#### PUT /api/tasks/:id

Update an existing task (partial updates supported).

**Request Body:**

```json
{
    "title": "Updated title",
    "status": "in-progress"
}
```

**Notes:**

- All fields are optional
- At least one field must be provided
- Only provided fields will be updated

**Response (200 OK):**

```json
{
    "id": 1,
    "title": "Updated title",
    "status": "in-progress",
    "userId": 1
}
```

**Error (404 Not Found):**

```json
{
    "error": "Task not found",
    "code": "TASK_NOT_FOUND"
}
```

### Statistics

#### GET /api/stats

Get statistics about users and tasks.

**Response:**

```json
{
    "users": {
        "total": 3
    },
    "tasks": {
        "total": 5,
        "pending": 2,
        "inProgress": 1,
        "completed": 2
    }
}
```

### Cache Statistics

#### GET /api/cache/stats

Get cache performance statistics.

**Response:**

```json
{
    "entries": 5,
    "hits": 42,
    "misses": 8,
    "hitRate": 84.0,
    "sets": 10,
    "invalidations": 3,
    "evictions": 2,
    "ttl": "5m0s"
}
```

## Error Responses

All errors follow a standard format:

```json
{
    "error": "Error message",
    "code": "ERROR_CODE"
}
```

### HTTP Status Codes

| Status Code | Description                    |
| ----------- | ------------------------------ |
| 200         | Success                        |
| 201         | Created                        |
| 400         | Bad Request (validation error) |
| 404         | Not Found                      |
| 405         | Method Not Allowed             |
| 409         | Conflict (duplicate resource)  |
| 500         | Internal Server Error          |

### Common Error Codes

- `VALIDATION_ERROR`: Input validation failed
- `INVALID_JSON`: Malformed JSON in request body
- `METHOD_NOT_ALLOWED`: HTTP method not supported
- `TASK_NOT_FOUND`: Task with specified ID does not exist
- `DUPLICATE_EMAIL`: Email already exists
- `BUSINESS_RULE_ERROR`: Business rule violation

## Data Persistence

### Automatic Saving

Data is automatically saved to disk after any modification (create, update) with:

- **Debouncing**: Saves are debounced by 500ms to prevent excessive I/O
- **Async Processing**: Saves happen in background goroutines
- **Backup System**: Previous data is backed up before each save

### File Format

Data is stored as JSON in the format:

```json
{
  "users": [...],
  "tasks": [...],
  "nextUserId": 4,
  "nextTaskId": 4,
  "savedAt": "2026-01-14T10:30:00Z"
}
```

### Backup Files

- Primary file: `data.json`
- Backup file: `data.json.backup`
- Temporary file during save: `data.json.tmp`

## Caching

### Cache Configuration

- **TTL**: 5 minutes
- **Cleanup Interval**: 1 minute
- **Cache Keys**:
    - `users:all`: All users
    - `tasks:*`: Tasks with various filters
    - `stats`: Statistics

### Cache Invalidation

Cache is automatically invalidated on:

- User creation → invalidates `users:all`
- Task creation/update → invalidates all `tasks:*` and `stats`

## Architecture

### Project Structure

```
go-backend/
├── main.go           # Application entry point
├── server.go         # HTTP server and routing
├── handlers.go       # Request handlers for CRUD operations
├── models.go         # Data models and request/response types
├── data.go           # In-memory data store
├── validation.go     # Input validation logic
├── cache.go          # Caching implementation
├── persistence.go    # File-based persistence
├── middleware.go     # HTTP middleware (logging, CORS)
└── *_test.go         # Test files
```

### Key Components

#### DataStore

Thread-safe in-memory data storage with mutex-protected operations.

#### Cache

In-memory cache with:

- TTL-based expiration
- Background cleanup worker
- Pattern-based invalidation
- Performance statistics

#### PersistenceManager

Handles file I/O with:

- Asynchronous saves with debouncing
- Automatic backups
- Data validation on load
- Graceful error handling

#### Middleware

- **LoggingMiddleware**: Logs all HTTP requests with method, path, status, duration, size, and client IP
- **CORSMiddleware**: Handles CORS headers (available for future use)

## Testing

### Run All Tests

```bash
go test -v
```

### Run Tests with Coverage

```bash
go test -v -cover
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Test Coverage

- Overall: 45.3%
- validation.go: 96-100%
- data.go: 63.5%
- handlers.go: 65.8%

### Test Files

- `data_test.go`: DataStore unit tests (13 test cases, 25 subtests)
- `validation_test.go`: Validation tests (5 test cases, 53 subtests)
- `server_test.go`: HTTP integration tests (14 test cases, 23 subtests)

## Development

### Code Style

The codebase follows Go best practices:

- Standard library only (no external dependencies)
- Comprehensive GoDoc comments on all exported types and functions
- Table-driven tests
- Thread-safe operations with proper mutex usage
- Structured logging

### Adding New Endpoints

1. Define request/response models in `models.go`
2. Add validation logic in `validation.go`
3. Implement handler in `handlers.go`
4. Register route in `server.go` with middleware
5. Add tests in appropriate `*_test.go` file

### Business Rules

Custom business rules can be added in `validation.go`:

- `ValidateBusinessRules()`: User-level rules
- `ValidateTaskBusinessRules()`: Task-level rules

## Performance

### Caching Benefits

With caching enabled, typical performance:

- First request: Cache miss, full data store query
- Subsequent requests (within 5 min): Cache hit, ~10x faster
- Typical hit rate: 70-90% after warm-up

### Persistence Performance

- Save operations: Asynchronous, non-blocking
- Load operations: Synchronous on startup
- Typical save time: < 10ms for moderate datasets

## Future Enhancements

Potential improvements (code structure already supports):

- Database integration (PostgreSQL, MySQL)
- Authentication and authorization (JWT)
- Rate limiting
- Enhanced metrics and monitoring
- WebSocket support for real-time updates
- Pagination for large result sets
- Advanced filtering and search
- Task deletion and bulk operations

## License

MIT License

## Contributing

Contributions are welcome! Please ensure:

- All tests pass
- Code is properly documented with GoDoc comments
- New features include tests
- Follow existing code style
