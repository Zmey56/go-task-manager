# API Documentation

Complete API reference for the Task Management API.

## Base URL

```
http://localhost:8080
```

## Content Type

All requests and responses use `application/json` unless otherwise specified.

## CORS

The API supports CORS with the following headers:
- `Access-Control-Allow-Origin: *`
- `Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS`
- `Access-Control-Allow-Headers: Content-Type, Authorization`

---

## Endpoints

### Health Check

#### `GET /health`

Check if the server is running and healthy.

**Parameters:** None

**Response:**

| Field | Type | Description |
|-------|------|-------------|
| status | string | Server status ("ok") |
| message | string | Status message |

**Example Request:**
```bash
curl http://localhost:8080/health
```

**Example Response:**
```json
{
  "status": "ok",
  "message": "Go backend is running"
}
```

**Status Codes:**
- `200 OK`: Server is healthy

---

## Users

### List Users

#### `GET /api/users`

Retrieve a list of all users.

**Parameters:** None

**Response:**

| Field | Type | Description |
|-------|------|-------------|
| users | User[] | Array of user objects |
| count | integer | Total number of users |

**User Object:**

| Field | Type | Description |
|-------|------|-------------|
| id | integer | Unique user identifier |
| name | string | User's full name |
| email | string | User's email address |
| role | string | User's role (developer, designer, manager, admin) |

**Example Request:**
```bash
curl http://localhost:8080/api/users
```

**Example Response:**
```json
{
  "users": [
    {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "role": "developer"
    },
    {
      "id": 2,
      "name": "Jane Smith",
      "email": "jane@example.com",
      "role": "designer"
    }
  ],
  "count": 2
}
```

**Status Codes:**
- `200 OK`: Success

---

### Get User by ID

#### `GET /api/users/:id`

Retrieve a specific user by their ID.

**URL Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| id | integer | Yes | User ID |

**Response:** Single User object

**Example Request:**
```bash
curl http://localhost:8080/api/users/1
```

**Example Response:**
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "role": "developer"
}
```

**Status Codes:**
- `200 OK`: User found
- `400 Bad Request`: Invalid user ID format
- `404 Not Found`: User not found

---

### Create User

#### `POST /api/users`

Create a new user.

**Request Body:**

| Field | Type | Required | Constraints |
|-------|------|----------|-------------|
| name | string | Yes | 2-100 characters |
| email | string | Yes | Valid email format, must be unique |
| role | string | Yes | One of: developer, designer, manager, admin |

**Response:** Created User object with assigned ID

**Example Request:**
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice Johnson",
    "email": "alice@example.com",
    "role": "developer"
  }'
```

**Example Response:**
```json
{
  "id": 4,
  "name": "Alice Johnson",
  "email": "alice@example.com",
  "role": "developer"
}
```

**Validation Rules:**
- **name**:
  - Required, cannot be empty
  - Minimum 2 characters
  - Maximum 100 characters
  - Cannot be reserved names: "system", "admin", "root"
- **email**:
  - Required, cannot be empty
  - Must be valid email format (lowercase, contains @)
  - Must be unique (no duplicates)
- **role**:
  - Required, cannot be empty
  - Must be one of: "developer", "designer", "manager", "admin"

**Status Codes:**
- `201 Created`: User successfully created
- `400 Bad Request`: Validation error
- `409 Conflict`: Email already exists

**Error Response Example:**
```json
{
  "error": "validation failed: email format is invalid",
  "code": "VALIDATION_ERROR"
}
```

---

## Tasks

### List Tasks

#### `GET /api/tasks`

Retrieve a list of tasks with optional filtering.

**Query Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| status | string | No | Filter by status (pending, in-progress, completed) |
| userId | integer | No | Filter by user ID |

**Response:**

| Field | Type | Description |
|-------|------|-------------|
| tasks | Task[] | Array of task objects |
| count | integer | Total number of tasks |

**Task Object:**

| Field | Type | Description |
|-------|------|-------------|
| id | integer | Unique task identifier |
| title | string | Task title |
| status | string | Task status (pending, in-progress, completed) |
| userId | integer | ID of assigned user |

**Example Requests:**
```bash
# Get all tasks
curl http://localhost:8080/api/tasks

# Get pending tasks only
curl http://localhost:8080/api/tasks?status=pending

# Get tasks for specific user
curl http://localhost:8080/api/tasks?userId=1

# Get pending tasks for specific user
curl http://localhost:8080/api/tasks?status=pending&userId=1
```

**Example Response:**
```json
{
  "tasks": [
    {
      "id": 1,
      "title": "Implement authentication",
      "status": "pending",
      "userId": 1
    },
    {
      "id": 2,
      "title": "Design user interface",
      "status": "in-progress",
      "userId": 2
    }
  ],
  "count": 2
}
```

**Status Codes:**
- `200 OK`: Success

---

### Create Task

#### `POST /api/tasks`

Create a new task.

**Request Body:**

| Field | Type | Required | Constraints |
|-------|------|----------|-------------|
| title | string | Yes | 3-200 characters |
| status | string | Yes | One of: pending, in-progress, completed |
| userId | integer | Yes | Must reference existing user |

**Response:** Created Task object with assigned ID

**Example Request:**
```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Implement caching layer",
    "status": "pending",
    "userId": 1
  }'
```

**Example Response:**
```json
{
  "id": 4,
  "title": "Implement caching layer",
  "status": "pending",
  "userId": 1
}
```

**Validation Rules:**
- **title**:
  - Required, cannot be empty
  - Minimum 3 characters
  - Maximum 200 characters
  - Cannot be duplicate for same user
- **status**:
  - Required, cannot be empty
  - Must be one of: "pending", "in-progress", "completed"
- **userId**:
  - Required, must be positive integer
  - User must exist in the system
  - Managers cannot have "in-progress" tasks (business rule)

**Status Codes:**
- `201 Created`: Task successfully created
- `400 Bad Request`: Validation error

**Error Response Examples:**
```json
{
  "error": "validation failed: user with ID 999 does not exist",
  "code": "VALIDATION_ERROR"
}
```

```json
{
  "error": "managers cannot have in-progress tasks",
  "code": "BUSINESS_RULE_ERROR"
}
```

---

### Update Task

#### `PUT /api/tasks/:id`

Update an existing task. Supports partial updates - only provide fields you want to change.

**URL Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| id | integer | Yes | Task ID |

**Request Body:**

| Field | Type | Required | Constraints |
|-------|------|----------|-------------|
| title | string | No | 3-200 characters if provided |
| status | string | No | One of: pending, in-progress, completed |
| userId | integer | No | Must reference existing user |

**Note:** At least one field must be provided for update.

**Response:** Updated Task object

**Example Requests:**
```bash
# Update only status
curl -X PUT http://localhost:8080/api/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'

# Update title and status
curl -X PUT http://localhost:8080/api/tasks/2 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated task title",
    "status": "in-progress"
  }'

# Update all fields
curl -X PUT http://localhost:8080/api/tasks/3 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Completely updated task",
    "status": "completed",
    "userId": 2
  }'
```

**Example Response:**
```json
{
  "id": 1,
  "title": "Implement authentication",
  "status": "completed",
  "userId": 1
}
```

**Validation Rules:**
- At least one field (title, status, or userId) must be provided
- If **title** is provided:
  - Cannot be empty
  - Minimum 3 characters
  - Maximum 200 characters
- If **status** is provided:
  - Cannot be empty
  - Must be one of: "pending", "in-progress", "completed"
- If **userId** is provided:
  - Must be positive integer
  - User must exist in the system

**Status Codes:**
- `200 OK`: Task successfully updated
- `400 Bad Request`: Validation error or no fields provided
- `404 Not Found`: Task not found

**Error Response Examples:**
```json
{
  "error": "Task not found",
  "code": "TASK_NOT_FOUND"
}
```

```json
{
  "error": "validation failed: at least one field (title, status, userId) must be provided for update",
  "code": "VALIDATION_ERROR"
}
```

---

## Statistics

### Get Statistics

#### `GET /api/stats`

Get statistics about users and tasks in the system.

**Parameters:** None

**Response:**

| Field | Type | Description |
|-------|------|-------------|
| users.total | integer | Total number of users |
| tasks.total | integer | Total number of tasks |
| tasks.pending | integer | Number of pending tasks |
| tasks.inProgress | integer | Number of in-progress tasks |
| tasks.completed | integer | Number of completed tasks |

**Example Request:**
```bash
curl http://localhost:8080/api/stats
```

**Example Response:**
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

**Status Codes:**
- `200 OK`: Success

---

## Cache

### Get Cache Statistics

#### `GET /api/cache/stats`

Get performance statistics about the caching system.

**Parameters:** None

**Response:**

| Field | Type | Description |
|-------|------|-------------|
| entries | integer | Current number of cache entries |
| hits | integer | Total number of cache hits |
| misses | integer | Total number of cache misses |
| hitRate | float | Cache hit rate percentage (0-100) |
| sets | integer | Total number of cache writes |
| invalidations | integer | Total number of cache invalidations |
| evictions | integer | Total number of expired entries evicted |
| ttl | string | Time-to-live duration for cache entries |

**Example Request:**
```bash
curl http://localhost:8080/api/cache/stats
```

**Example Response:**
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

**Status Codes:**
- `200 OK`: Success

---

## Error Handling

### Standard Error Response

All errors follow a standard format:

```json
{
  "error": "Human-readable error message",
  "code": "ERROR_CODE",
  "details": "Optional additional details",
  "path": "Optional request path"
}
```

### HTTP Status Codes

| Status Code | Meaning | When It Occurs |
|-------------|---------|----------------|
| 200 | OK | Successful GET, PUT request |
| 201 | Created | Successful POST request |
| 400 | Bad Request | Invalid input, validation error |
| 404 | Not Found | Resource not found |
| 405 | Method Not Allowed | Invalid HTTP method for endpoint |
| 409 | Conflict | Resource conflict (e.g., duplicate email) |
| 500 | Internal Server Error | Server-side error |

### Error Codes

| Code | Description |
|------|-------------|
| `VALIDATION_ERROR` | Input validation failed |
| `INVALID_JSON` | Malformed JSON in request body |
| `METHOD_NOT_ALLOWED` | HTTP method not supported for this endpoint |
| `TASK_NOT_FOUND` | Task with specified ID does not exist |
| `DUPLICATE_EMAIL` | Email address already exists |
| `BUSINESS_RULE_ERROR` | Business rule violation |
| `INVALID_TASK_ID` | Task ID format is invalid |
| `INTERNAL_ERROR` | Internal server error |

### Example Error Responses

**Validation Error:**
```json
{
  "error": "validation failed: email format is invalid",
  "code": "VALIDATION_ERROR"
}
```

**Not Found Error:**
```json
{
  "error": "Task not found",
  "code": "TASK_NOT_FOUND"
}
```

**Conflict Error:**
```json
{
  "error": "user with email alice@example.com already exists",
  "code": "DUPLICATE_EMAIL"
}
```

---

## Rate Limiting

Currently not implemented. All requests are allowed.

## Authentication

Currently not implemented. All endpoints are publicly accessible.

## Pagination

Currently not implemented. All list endpoints return all results.

---

## Caching Behavior

The API implements caching to improve performance:

- **Cache Duration**: 5 minutes (TTL)
- **Cached Endpoints**:
  - `GET /api/users` - All users list
  - `GET /api/tasks` - Tasks list (cached per filter combination)
  - `GET /api/stats` - Statistics

- **Cache Invalidation**:
  - Creating a user invalidates the users cache
  - Creating or updating a task invalidates all task caches and stats cache
  - Cache automatically expires after 5 minutes

- **Cache Keys**:
  - Users: `users:all`
  - Tasks: `tasks:all`, `tasks:status:<status>`, `tasks:user:<userId>`, etc.
  - Stats: `stats`

---

## Data Persistence

All data is automatically persisted to disk:

- **File**: `data.json` (configurable via `DATA_FILE` environment variable)
- **Backup File**: `data.json.backup`
- **Save Behavior**: Asynchronous with 500ms debouncing
- **Load Behavior**: On server startup, with graceful fallback to default data

---

## Request Logging

All requests are logged with the following format:

```
method=GET path=/api/users status=200 duration=2.5ms size=156 remote=127.0.0.1:58392
```

Log fields:
- `method`: HTTP method
- `path`: Request path
- `status`: HTTP status code
- `duration`: Request processing duration
- `size`: Response size in bytes
- `remote`: Client IP address
