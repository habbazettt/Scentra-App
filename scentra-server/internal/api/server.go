// Package api provides the HTTP API layer using Fiber.
package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/scentra/scentra-server/internal/config"
	"github.com/scentra/scentra-server/internal/repository"
	"github.com/scentra/scentra-server/internal/session"
)

// Server wraps the Fiber app with configuration.
type Server struct {
	App          *fiber.App
	Config       *config.Config
	SessionStore *session.Store
	PerfumeRepo  *repository.PerfumeRepository
}

// NewServer creates a new API server with middleware.
func NewServer(cfg *config.Config) *Server {
	app := fiber.New(fiber.Config{
		AppName:      "Scentra API",
		ErrorHandler: errorHandler,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// Request logging
	if cfg.IsDevelopment() {
		app.Use(logger.New(logger.Config{
			Format: "[${time}] ${status} - ${method} ${path} (${latency})\n",
		}))
	} else {
		app.Use(logger.New(logger.Config{
			Format: `{"time":"${time}","status":${status},"method":"${method}","path":"${path}","latency":"${latency}"}` + "\n",
		}))
	}

	return &Server{
		App:          app,
		Config:       cfg,
		SessionStore: session.DefaultStore(),
		PerfumeRepo:  repository.NewPerfumeRepository(),
	}
}

// SetupRoutes registers all API routes.
func (s *Server) SetupRoutes() {
	// Health check
	s.App.Get("/health", s.handleHealth)

	// API v1 group
	v1 := s.App.Group("/api/v1")

	// Exploration endpoints
	exploration := v1.Group("/exploration")
	exploration.Post("/start", s.handleStartExploration)
	exploration.Post("/step", s.handleExplorationStep)

	// Recommendation endpoint
	v1.Get("/recommendations", s.handleGetRecommendations)

	// Comparison endpoint
	v1.Get("/compare", s.handleCompare)
}

// Start runs the server on the configured port.
func (s *Server) Start() error {
	return s.App.Listen(":" + s.Config.AppPort)
}

// errorHandler is the global error handler.
func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"error":   true,
		"message": message,
	})
}
