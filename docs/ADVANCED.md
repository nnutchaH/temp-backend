# Advanced Features Documentation

This document describes advanced features and patterns you can implement in your Go Fiber backend.

## Advanced Configuration

### Environment Variables

Use environment variables for configuration instead of hardcoding values:

```go
type Config struct {
    Port        string
    Environment string
    AppName     string
    DatabaseURL string
    JWTSecret   string
}

func LoadConfig() *Config {
    return &Config{
        Port:        getEnv("PORT", "3000"),
        Environment: getEnv("APP_ENV", "development"),
        AppName:     getEnv("APP_NAME", "My App"),
        DatabaseURL: getEnv("DATABASE_URL", ""),
        JWTSecret:   getEnv("JWT_SECRET", ""),
    }
}
```

### Advanced Middleware

1. **Rate Limiting**
```bash
go get github.com/gofiber/fiber/v2/middleware/limiter
```

```go
import "github.com/gofiber/fiber/v2/middleware/limiter"

app.Use(limiter.New(limiter.Config{
    Max:        20,
    Expiration: 30 * time.Second,
}))
```

2. **JWT Authentication**
```bash
go get github.com/gofiber/jwt/v3
```

```go
import jwtware "github.com/gofiber/jwt/v3"

app.Use(jwtware.New(jwtware.Config{
    SigningKey: []byte("secret"),
}))
```

3. **Request ID**
```go
import "github.com/gofiber/fiber/v2/middleware/requestid"

app.Use(requestid.New())
```

4. **Helmet (Security Headers)**
```go
import "github.com/gofiber/helmet/v2"

app.Use(helmet.New())
```

## Database Integration

### PostgreSQL with GORM
```bash
go get gorm.io/gorm
go get gorm.io/driver/postgres
```

```go
import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

type User struct {
    ID    uint   `gorm:"primarykey"`
    Name  string `gorm:"not null"`
    Email string `gorm:"uniqueIndex;not null"`
}

func connectDB() *gorm.DB {
    dsn := "host=localhost user=postgres password=password dbname=mydb port=5432"
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Failed to connect to database")
    }
    return db
}
```

### MongoDB
```bash
go get go.mongodb.org/mongo-driver/mongo
```

## Validation

### Using go-playground/validator
```bash
go get github.com/go-playground/validator/v10
```

```go
import "github.com/go-playground/validator/v10"

type CreateUserRequest struct {
    Name  string `json:"name" validate:"required,min=2,max=50"`
    Email string `json:"email" validate:"required,email"`
    Age   int    `json:"age" validate:"min=0,max=150"`
}

func validateStruct(s interface{}) error {
    validate := validator.New()
    return validate.Struct(s)
}
```

## File Upload

```go
import "mime/multipart"

api.Post("/upload", func(c *fiber.Ctx) error {
    file, err := c.FormFile("image")
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "No file uploaded"})
    }

    // Validate file type
    if !strings.HasPrefix(file.Header.Get("Content-Type"), "image/") {
        return c.Status(400).JSON(fiber.Map{"error": "Only images allowed"})
    }

    // Save file
    return c.SaveFile(file, fmt.Sprintf("./uploads/%s", file.Filename))
})
```

## Testing

### Unit Tests
```go
package main

import (
    "testing"
    "net/http/httptest"
    "github.com/gofiber/fiber/v2"
    "github.com/stretchr/testify/assert"
)

func TestHealthEndpoint(t *testing.T) {
    app := fiber.New()
    app.Get("/health", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{"status": "ok"})
    })

    req := httptest.NewRequest("GET", "/health", nil)
    resp, _ := app.Test(req)

    assert.Equal(t, 200, resp.StatusCode)
}
```

## Logging

### Structured Logging with Logrus
```bash
go get github.com/sirupsen/logrus
```

```go
import "github.com/sirupsen/logrus"

func setupLogger() *logrus.Logger {
    logger := logrus.New()
    logger.SetFormatter(&logrus.JSONFormatter{})
    return logger
}
```

## Caching

### Redis Integration
```bash
go get github.com/go-redis/redis/v8
```

```go
import "github.com/go-redis/redis/v8"

func setupRedis() *redis.Client {
    return redis.NewClient(&redis.Options{
        Addr:     "localhost:6379",
        Password: "",
        DB:       0,
    })
}
```

## WebSocket Support

```bash
go get github.com/gofiber/websocket/v2
```

```go
import "github.com/gofiber/websocket/v2"

app.Get("/ws", websocket.New(func(c *websocket.Conn) {
    for {
        mt, msg, err := c.ReadMessage()
        if err != nil {
            break
        }
        c.WriteMessage(mt, msg)
    }
}))
```

## Graceful Shutdown

```go
import (
    "os"
    "os/signal"
    "syscall"
)

func main() {
    app := fiber.New()
    
    // Setup routes...
    
    // Start server in goroutine
    go func() {
        if err := app.Listen(":3000"); err != nil {
            log.Panic(err)
        }
    }()

    // Wait for interrupt signal
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt, syscall.SIGTERM)
    <-c

    // Graceful shutdown
    log.Println("Shutting down server...")
    app.Shutdown()
}
```

## Production Deployment

### Docker
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 3000
CMD ["./main"]
```

### Environment-specific Configurations
```go
func setupApp(config *Config) *fiber.App {
    var fiberConfig fiber.Config
    
    if config.Environment == "production" {
        fiberConfig.Prefork = true
        fiberConfig.DisableStartupMessage = true
    }
    
    return fiber.New(fiberConfig)
}
```

## Performance Optimization

1. **Enable Prefork in Production**
2. **Use Connection Pooling for Databases**
3. **Implement Caching Strategies**
4. **Use Compression Middleware**
5. **Optimize Database Queries**
6. **Monitor with Prometheus/Grafana**

## Security Best Practices

1. **Use HTTPS in Production**
2. **Validate All Input Data**
3. **Implement Rate Limiting**
4. **Use Security Headers (Helmet)**
5. **Sanitize Database Queries**
6. **Keep Dependencies Updated**
7. **Use Environment Variables for Secrets**
8. **Implement Proper Authentication**

## Monitoring and Observability

### Prometheus Metrics
```bash
go get github.com/gofiber/adaptor/v2
go get github.com/prometheus/client_golang/prometheus
```

```go
import (
    "github.com/gofiber/adaptor/v2"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))
```

This documentation provides a foundation for building production-ready Go applications with Fiber framework.
