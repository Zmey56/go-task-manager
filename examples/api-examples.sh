#!/bin/bash

# API Usage Examples for Go Backend
# Make sure the server is running on http://localhost:8080

BASE_URL="http://localhost:8080"

echo "================================"
echo "Go Backend API Usage Examples"
echo "================================"
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 1. Health Check
echo -e "${BLUE}1. Health Check${NC}"
echo "GET /health"
curl -X GET "$BASE_URL/health" | jq .
echo -e "\n"

# 2. Get All Users
echo -e "${BLUE}2. Get All Users${NC}"
echo "GET /api/users"
curl -X GET "$BASE_URL/api/users" | jq .
echo -e "\n"

# 3. Create a New User
echo -e "${BLUE}3. Create a New User${NC}"
echo "POST /api/users"
curl -X POST "$BASE_URL/api/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice Johnson",
    "email": "alice@example.com",
    "role": "developer"
  }' | jq .
echo -e "\n"

# 4. Get User by ID
echo -e "${BLUE}4. Get User by ID${NC}"
echo "GET /api/users/1"
curl -X GET "$BASE_URL/api/users/1" | jq .
echo -e "\n"

# 5. Get All Tasks
echo -e "${BLUE}5. Get All Tasks${NC}"
echo "GET /api/tasks"
curl -X GET "$BASE_URL/api/tasks" | jq .
echo -e "\n"

# 6. Filter Tasks by Status
echo -e "${BLUE}6. Filter Tasks by Status (pending)${NC}"
echo "GET /api/tasks?status=pending"
curl -X GET "$BASE_URL/api/tasks?status=pending" | jq .
echo -e "\n"

# 7. Filter Tasks by User ID
echo -e "${BLUE}7. Filter Tasks by User ID (userId=1)${NC}"
echo "GET /api/tasks?userId=1"
curl -X GET "$BASE_URL/api/tasks?userId=1" | jq .
echo -e "\n"

# 8. Filter Tasks by Status and User ID
echo -e "${BLUE}8. Filter Tasks by Status and User ID${NC}"
echo "GET /api/tasks?status=in-progress&userId=2"
curl -X GET "$BASE_URL/api/tasks?status=in-progress&userId=2" | jq .
echo -e "\n"

# 9. Create a New Task
echo -e "${BLUE}9. Create a New Task${NC}"
echo "POST /api/tasks"
curl -X POST "$BASE_URL/api/tasks" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Write API documentation",
    "status": "in-progress",
    "userId": 1
  }' | jq .
echo -e "\n"

# 10. Update a Task (Partial Update)
echo -e "${BLUE}10. Update a Task (Partial Update)${NC}"
echo "PUT /api/tasks/1"
curl -X PUT "$BASE_URL/api/tasks/1" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "completed"
  }' | jq .
echo -e "\n"

# 11. Update Multiple Task Fields
echo -e "${BLUE}11. Update Multiple Task Fields${NC}"
echo "PUT /api/tasks/2"
curl -X PUT "$BASE_URL/api/tasks/2" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated: Design user interface",
    "status": "completed",
    "userId": 2
  }' | jq .
echo -e "\n"

# 12. Get Statistics
echo -e "${BLUE}12. Get Statistics${NC}"
echo "GET /api/stats"
curl -X GET "$BASE_URL/api/stats" | jq .
echo -e "\n"

# 13. Get Cache Statistics
echo -e "${BLUE}13. Get Cache Statistics${NC}"
echo "GET /api/cache/stats"
curl -X GET "$BASE_URL/api/cache/stats" | jq .
echo -e "\n"

# 14. Error Example: Invalid User Creation (missing required fields)
echo -e "${BLUE}14. Error Example: Invalid User Creation${NC}"
echo "POST /api/users (missing email)"
curl -X POST "$BASE_URL/api/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Bob",
    "role": "developer"
  }' | jq .
echo -e "\n"

# 15. Error Example: Invalid Task Status
echo -e "${BLUE}15. Error Example: Invalid Task Status${NC}"
echo "POST /api/tasks (invalid status)"
curl -X POST "$BASE_URL/api/tasks" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test task",
    "status": "invalid-status",
    "userId": 1
  }' | jq .
echo -e "\n"

# 16. Error Example: Task with Non-existent User
echo -e "${BLUE}16. Error Example: Task with Non-existent User${NC}"
echo "POST /api/tasks (userId=999 doesn't exist)"
curl -X POST "$BASE_URL/api/tasks" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test task",
    "status": "pending",
    "userId": 999
  }' | jq .
echo -e "\n"

# 17. Error Example: Update Non-existent Task
echo -e "${BLUE}17. Error Example: Update Non-existent Task${NC}"
echo "PUT /api/tasks/999"
curl -X PUT "$BASE_URL/api/tasks/999" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "completed"
  }' | jq .
echo -e "\n"

echo -e "${GREEN}================================${NC}"
echo -e "${GREEN}All Examples Completed!${NC}"
echo -e "${GREEN}================================${NC}"
