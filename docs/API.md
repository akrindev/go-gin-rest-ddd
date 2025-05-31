# API Documentation

## Base URL
```
http://localhost:8080
```

## Authentication
Currently, the API does not require authentication. This can be extended in the future.

## Response Format

All API responses follow a consistent format:

### Success Response
```json
{
  "success": true,
  "message": "Operation successful",
  "data": {
    // Response data here
  }
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error message",
  "error": "Detailed error description"
}
```

## Endpoints

### Health Check

#### GET /health
Check if the server is running.

**Response:**
```json
{
  "status": "ok",
  "message": "Server is running"
}
```

### Users

#### POST /api/v1/users
Create a new user.

**Request Body:**
```json
{
  "first_name": "John",
  "last_name": "Doe",
  "email": "john.doe@example.com",
  "phone": "1234567890",
  "age": 30
}
```

**Validation Rules:**
- `first_name`: Required, 2-50 characters
- `last_name`: Required, 2-50 characters
- `email`: Required, valid email format, unique
- `phone`: Optional, 10-15 characters, unique if provided
- `age`: Required, 1-120

**Response (201 Created):**
```json
{
  "success": true,
  "message": "User created successfully",
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@example.com",
    "phone": "1234567890",
    "age": 30,
    "is_active": true,
    "created_at": "2023-01-01T12:00:00Z",
    "updated_at": "2023-01-01T12:00:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request`: Invalid request body or validation errors
- `409 Conflict`: User with email already exists
- `500 Internal Server Error`: Server error

#### GET /api/v1/users
Get all users with pagination.

**Query Parameters:**
- `limit` (optional): Number of users to return (default: 10, max: 100)
- `offset` (optional): Number of users to skip (default: 0)

**Example:**
```
GET /api/v1/users?limit=20&offset=0
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Users retrieved successfully",
  "data": {
    "users": [
      {
        "id": "123e4567-e89b-12d3-a456-426614174000",
        "first_name": "John",
        "last_name": "Doe",
        "email": "john.doe@example.com",
        "phone": "1234567890",
        "age": 30,
        "is_active": true,
        "created_at": "2023-01-01T12:00:00Z",
        "updated_at": "2023-01-01T12:00:00Z"
      }
    ],
    "total": 1,
    "limit": 10,
    "offset": 0
  }
}
```

#### GET /api/v1/users/:id
Get a user by ID.

**Path Parameters:**
- `id`: User UUID

**Response (200 OK):**
```json
{
  "success": true,
  "message": "User retrieved successfully",
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@example.com",
    "phone": "1234567890",
    "age": 30,
    "is_active": true,
    "created_at": "2023-01-01T12:00:00Z",
    "updated_at": "2023-01-01T12:00:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request`: Invalid user ID format
- `404 Not Found`: User not found
- `500 Internal Server Error`: Server error

#### PUT /api/v1/users/:id
Update a user.

**Path Parameters:**
- `id`: User UUID

**Request Body (all fields optional):**
```json
{
  "first_name": "Jane",
  "last_name": "Smith",
  "email": "jane.smith@example.com",
  "phone": "0987654321",
  "age": 25,
  "is_active": false
}
```

**Validation Rules:**
- `first_name`: Optional, 2-50 characters if provided
- `last_name`: Optional, 2-50 characters if provided
- `email`: Optional, valid email format if provided, must be unique
- `phone`: Optional, 10-15 characters if provided, must be unique
- `age`: Optional, 1-120 if provided
- `is_active`: Optional, boolean if provided

**Response (200 OK):**
```json
{
  "success": true,
  "message": "User updated successfully",
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "first_name": "Jane",
    "last_name": "Smith",
    "email": "jane.smith@example.com",
    "phone": "0987654321",
    "age": 25,
    "is_active": false,
    "created_at": "2023-01-01T12:00:00Z",
    "updated_at": "2023-01-01T12:30:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request`: Invalid user ID format or validation errors
- `404 Not Found`: User not found
- `409 Conflict`: Email already exists
- `500 Internal Server Error`: Server error

#### DELETE /api/v1/users/:id
Delete a user.

**Path Parameters:**
- `id`: User UUID

**Response (200 OK):**
```json
{
  "success": true,
  "message": "User deleted successfully",
  "data": null
}
```

**Error Responses:**
- `400 Bad Request`: Invalid user ID format
- `404 Not Found`: User not found
- `500 Internal Server Error`: Server error

#### GET /api/v1/users/email/:email
Get a user by email.

**Path Parameters:**
- `email`: User email address

**Response (200 OK):**
```json
{
  "success": true,
  "message": "User retrieved successfully",
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@example.com",
    "phone": "1234567890",
    "age": 30,
    "is_active": true,
    "created_at": "2023-01-01T12:00:00Z",
    "updated_at": "2023-01-01T12:00:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request`: Email is required
- `404 Not Found`: User not found
- `500 Internal Server Error`: Server error

### Documentation

#### GET /docs
Get API documentation overview.

**Response (200 OK):**
```json
{
  "message": "API Documentation",
  "version": "v1",
  "endpoints": {
    "health": "GET /health",
    "users": {
      "create": "POST /api/v1/users",
      "list": "GET /api/v1/users",
      "get": "GET /api/v1/users/:id",
      "update": "PUT /api/v1/users/:id",
      "delete": "DELETE /api/v1/users/:id",
      "get_by_email": "GET /api/v1/users/email/:email"
    }
  }
}
```

## HTTP Status Codes

- `200 OK`: Request successful
- `201 Created`: Resource created successfully
- `400 Bad Request`: Invalid request data
- `404 Not Found`: Resource not found
- `409 Conflict`: Resource already exists
- `500 Internal Server Error`: Server error

## Error Handling

The API uses consistent error handling with descriptive messages. All errors include:
- `success`: Always `false` for errors
- `message`: Human-readable error message
- `error`: Detailed error description

## Rate Limiting

Currently, no rate limiting is implemented. This can be added in the future.

## CORS

The API supports Cross-Origin Resource Sharing (CORS) with the following configuration:
- `Access-Control-Allow-Origin`: `*`
- `Access-Control-Allow-Methods`: `GET, POST, PUT, DELETE, OPTIONS`
- `Access-Control-Allow-Headers`: `Content-Type, Authorization, etc.`

## Examples

### cURL Examples

#### Create a user:
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@example.com",
    "phone": "1234567890",
    "age": 30
  }'
```

#### Get all users:
```bash
curl http://localhost:8080/api/v1/users?limit=10&offset=0
```

#### Get user by ID:
```bash
curl http://localhost:8080/api/v1/users/123e4567-e89b-12d3-a456-426614174000
```

#### Update user:
```bash
curl -X PUT http://localhost:8080/api/v1/users/123e4567-e89b-12d3-a456-426614174000 \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Jane",
    "age": 31
  }'
```

#### Delete user:
```bash
curl -X DELETE http://localhost:8080/api/v1/users/123e4567-e89b-12d3-a456-426614174000
```

#### Get user by email:
```bash
curl http://localhost:8080/api/v1/users/email/john.doe@example.com