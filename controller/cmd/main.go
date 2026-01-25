package main

import (
	"distributed/controller/internal/config"
	"distributed/controller/internal/database"
	"distributed/controller/internal/handler"
	"distributed/controller/internal/middleware"
	"distributed/controller/internal/repository"
	"log"

	_ "distributed/controller/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

func init() {
	// Load env from file if exists
	if err := godotenv.Load(); err == nil {
		log.Println("Loaded .env file")
	}
}

// @title        Distributed Config Controller API
// @version      1.0
// @description  This is a sample server for a distributed configuration system.
// @termsOfService http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the token (admin-secret or agent-secret)
func main() {
	db, err := database.Connect(database.DBConfig{
		Path: config.DatabasePath,
	})
	if err != nil {
		log.Fatal(err)
	}

	agentRepo := repository.NewAgentRepository(db)
	configRepo := repository.NewConfigRepository(db)

	registerHandler := handler.NewRegisterHandler(agentRepo)
	configHandler := handler.NewConfigHandler(configRepo)

	app := fiber.New(fiber.Config{
		EnablePrintRoutes: true,
	})

	adminAuth := middleware.StaticAuth(config.AdminSecret)
	agentAuth := middleware.StaticAuth(config.AgentSecret)

	app.Post("/register", agentAuth, registerHandler.Register)
	app.Post("/config", adminAuth, configHandler.Update)
	app.Get("/config", agentAuth, configHandler.Get)

	// swagger
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	log.Fatal(app.Listen(":8080"))
}
