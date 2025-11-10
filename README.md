# Temp Backend

A Go backend application built with Fiber framework.

## Features

- **Fast**: Built on top of Fasthttp, one of the fastest HTTP engines for Go
- **Express-like**: Familiar API similar to Express.js
- **Middleware Support**: CORS, Logger, Recovery middleware included
- **JSON API**: RESTful API endpoints with JSON responses
- **Error Handling**: Global error handling with custom error responses

## Getting Started

### Prerequisites

- Go 1.17 or higher
- Git

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd temp-backend
```

2. Install dependencies:
```bash
go mod download
```

3. Run the application:
```bash
go run main.go
```

The server will start on `http://localhost:3000`

### Alternative: Build and run

```bash
go build -o app
./app
```

## API Endpoints

### Health Check
```
GET /api/v1/health
```

Response:
```json
{
  "status": "success",
  "message": "Server is running!"
}
```

### Hello World
```
GET /api/v1/hello?name=YourName
```

Response:
```json
{
  "message": "Hello, YourName!"
}
```

### Create User
```
POST /api/v1/users
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com"
}
```

Response:
```json
{
  "message": "User created successfully",
  "user": {
    "name": "John Doe",
    "email": "john@example.com"
  }
}
```

### Get User
```
GET /api/v1/users/123
```

Response:
```json
{
  "user_id": "123",
  "name": "John Doe",
  "email": "john@example.com"
}
```

## Project Structure

```
temp-backend/
├── main.go          # Main application file
├── go.mod          # Go modules file
├── go.sum          # Go modules checksum
├── README.md       # This file
└── public/         # Static files (optional)
```

## Configuration

The application uses the following default settings:

- **Port**: 3000 (can be changed in main.go)
- **CORS**: Enabled for all origins (configure in main.go for production)
- **Logging**: Request logging enabled
- **Error Recovery**: Panic recovery middleware enabled

## Middleware

The application includes several middleware:

- **Logger**: Logs HTTP requests
- **CORS**: Cross-Origin Resource Sharing support
- **Recover**: Recovers from panics and returns 500 status

## Development

### Adding New Routes

Add new routes in the `setupRoutes` function in `main.go`:

```go
api.Get("/new-route", func(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{
        "message": "New route response",
    })
})
```

### Error Handling

The application includes a global error handler that returns JSON error responses:

```go
return fiber.NewError(400, "Custom error message")
```

## Production Considerations

1. **Environment Variables**: Use environment variables for configuration
2. **Database**: Add database connection and models
3. **Authentication**: Implement JWT or other authentication mechanisms
4. **Validation**: Add request validation
5. **Logging**: Configure structured logging
6. **Security**: Add security headers and rate limiting

## Dependencies

- **Fiber v2**: Web framework
- **Standard Library**: No additional dependencies required for basic functionality

## License

This project is licensed under the MIT License.
