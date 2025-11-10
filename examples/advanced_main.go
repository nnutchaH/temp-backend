package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Config holds application configuration
type Config struct {
	Port        string
	Environment string
	AppName     string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		Port:        getEnv("PORT", "3000"),
		Environment: getEnv("APP_ENV", "development"),
		AppName:     getEnv("APP_NAME", "Advanced Fiber Backend"),
	}
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	// Load configuration
	config := LoadConfig()

	// Create Fiber app with advanced configuration
	app := fiber.New(fiber.Config{
		AppName: config.AppName,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error":       err.Error(),
				"status_code": code,
				"timestamp":   c.GetRespHeader("Date"),
			})
		},
	})

	// Enhanced middleware
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path} ${ip}\n",
	}))
	app.Use(recover.New())

	// Advanced CORS configuration
	corsConfig := cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: false,
		ExposeHeaders:    "Content-Length",
		MaxAge:           3600,
	}

	if config.Environment == "production" {
		corsConfig.AllowOrigins = "https://yourdomain.com"
		corsConfig.AllowCredentials = true
	}

	app.Use(cors.New(corsConfig))

	// Setup routes
	setupRoutes(app, config)

	// Server info
	log.Printf("🚀 Starting %s server", config.AppName)
	log.Printf("📍 Environment: %s", config.Environment)
	log.Printf("🌐 Server: http://localhost:%s", config.Port)
	log.Printf("🏥 Health: http://localhost:%s/api/v1/health", config.Port)
	
	log.Fatal(app.Listen(":" + config.Port))
}

func setupRoutes(app *fiber.App, config *Config) {
	// API versioning
	api := app.Group("/api/v1")

	// Enhanced health check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":      "healthy",
			"app_name":    config.AppName,
			"environment": config.Environment,
			"port":        config.Port,
			"timestamp":   c.GetRespHeader("Date"),
			"uptime":      "running",
		})
	})

	// Multi-language hello endpoint
	api.Get("/hello", func(c *fiber.Ctx) error {
		name := c.Query("name", "World")
		lang := c.Query("lang", "en")
		
		greetings := map[string]string{
			"en": "Hello, " + name + "!",
			"th": "สวัสดี, " + name + "!",
			"es": "¡Hola, " + name + "!",
			"fr": "Bonjour, " + name + "!",
			"de": "Hallo, " + name + "!",
			"ja": "こんにちは, " + name + "!",
			"ko": "안녕하세요, " + name + "!",
		}
		
		greeting, exists := greetings[lang]
		if !exists {
			greeting = greetings["en"]
		}
		
		return c.JSON(fiber.Map{
			"message":  greeting,
			"language": lang,
			"name":     name,
		})
	})

	// Advanced user creation with validation
	api.Post("/users", func(c *fiber.Ctx) error {
		type CreateUserRequest struct {
			Name     string   `json:"name" validate:"required,min=2,max=50"`
			Email    string   `json:"email" validate:"required,email"`
			Age      int      `json:"age,omitempty" validate:"min=0,max=150"`
			Tags     []string `json:"tags,omitempty"`
			Metadata fiber.Map `json:"metadata,omitempty"`
		}

		var req CreateUserRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid JSON format",
				"details": err.Error(),
			})
		}

		// Manual validation (in production, use a validation library)
		if req.Name == "" || len(req.Name) < 2 {
			return c.Status(400).JSON(fiber.Map{
				"error": "Name is required and must be at least 2 characters",
			})
		}

		if req.Email == "" {
			return c.Status(400).JSON(fiber.Map{
				"error": "Email is required",
			})
		}

		// Create user response
		user := fiber.Map{
			"id":       generateUserID(),
			"name":     req.Name,
			"email":    req.Email,
			"age":      req.Age,
			"tags":     req.Tags,
			"metadata": req.Metadata,
			"created_at": c.GetRespHeader("Date"),
		}

		return c.Status(201).JSON(fiber.Map{
			"success": true,
			"message": "User created successfully",
			"user":    user,
		})
	})

	// Get users with pagination and filtering
	api.Get("/users", func(c *fiber.Ctx) error {
		page := c.QueryInt("page", 1)
		limit := c.QueryInt("limit", 10)
		search := c.Query("search", "")
		sortBy := c.Query("sort", "name")

		// Simulate database query
		users := []fiber.Map{
			{"id": "usr_1", "name": "John Doe", "email": "john@example.com", "age": 30},
			{"id": "usr_2", "name": "Jane Smith", "email": "jane@example.com", "age": 25},
			{"id": "usr_3", "name": "Bob Johnson", "email": "bob@example.com", "age": 35},
		}

		// Apply search filter (simple example)
		if search != "" {
			filtered := []fiber.Map{}
			for _, user := range users {
				if contains(user["name"].(string), search) || 
				   contains(user["email"].(string), search) {
					filtered = append(filtered, user)
				}
			}
			users = filtered
		}

		// Calculate pagination
		total := len(users)
		start := (page - 1) * limit
		end := start + limit
		if end > total {
			end = total
		}
		if start > total {
			start = total
		}

		return c.JSON(fiber.Map{
			"success": true,
			"users":   users[start:end],
			"pagination": fiber.Map{
				"page":       page,
				"limit":      limit,
				"total":      total,
				"total_pages": (total + limit - 1) / limit,
				"has_next":    end < total,
				"has_prev":    page > 1,
			},
			"filters": fiber.Map{
				"search":  search,
				"sort_by": sortBy,
			},
		})
	})

	// Get single user with detailed response
	api.Get("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		
		if len(id) < 3 {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid user ID format",
			})
		}

		// Simulate user lookup
		user := fiber.Map{
			"id":         id,
			"name":       "John Doe",
			"email":      "john@example.com",
			"age":        30,
			"created_at": "2024-01-01T00:00:00Z",
			"updated_at": "2024-01-15T10:30:00Z",
			"profile": fiber.Map{
				"bio":      "Software developer",
				"location": "Bangkok, Thailand",
				"website":  "https://johndoe.dev",
			},
			"settings": fiber.Map{
				"notifications": true,
				"theme":        "dark",
				"language":     "en",
			},
		}

		return c.JSON(fiber.Map{
			"success": true,
			"user":    user,
		})
	})

	// Update user
	api.Put("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		
		type UpdateUserRequest struct {
			Name string `json:"name,omitempty"`
			Age  int    `json:"age,omitempty"`
		}

		var req UpdateUserRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid request body",
			})
		}

		// Simulate update
		return c.JSON(fiber.Map{
			"success": true,
			"message": "User updated successfully",
			"user_id": id,
			"updated_fields": req,
		})
	})

	// Delete user
	api.Delete("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		
		return c.JSON(fiber.Map{
			"success": true,
			"message": "User deleted successfully",
			"user_id": id,
		})
	})

	// Static files
	app.Static("/", "./public")

	// 404 handler for API routes
	api.Use("*", func(c *fiber.Ctx) error {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "API endpoint not found",
			"path":    c.Path(),
			"method":  c.Method(),
		})
	})
}

// Helper functions
func generateUserID() string {
	return "usr_" + randomString(8)
}

func randomString(length int) string {
	// Simple random string generator (use crypto/rand in production)
	chars := "abcdefghijklmnopqrstuvwxyz0123456789"
	result := ""
	for i := 0; i < length; i++ {
		result += string(chars[i%len(chars)])
	}
	return result
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr
}
