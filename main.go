package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Create Fiber app
	app := fiber.New(fiber.Config{
		// Global custom error handler
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "*",
	}))

	// Routes
	setupRoutes(app)

	// Start server
	log.Fatal(app.Listen(":3000"))
}

func setupRoutes(app *fiber.App) {
	// API routes
	api := app.Group("/api/v1")

	// Health check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "success",
			"message": "Server is running!",
		})
	})

	// Hello World route
	api.Get("/hello", func(c *fiber.Ctx) error {
		name := c.Query("name", "World")
		return c.JSON(fiber.Map{
			"message": "Hello, " + name + "!",
		})
	})

	// Example POST route
	api.Post("/users", func(c *fiber.Ctx) error {
		// Parse request body
		type User struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}

		var user User
		if err := c.BodyParser(&user); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		// Validate required fields
		if user.Name == "" || user.Email == "" {
			return c.Status(400).JSON(fiber.Map{
				"error": "Name and email are required",
			})
		}

		// Simulate user creation (in real app, save to database)
		return c.Status(201).JSON(fiber.Map{
			"message": "User created successfully",
			"user":    user,
		})
	})

	// Example route with parameter
	api.Get("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		return c.JSON(fiber.Map{
			"user_id": id,
			"name":    "John Doe",
			"email":   "john@example.com",
		})
	})

	// Static files (optional)
	app.Static("/", "./public")
}
