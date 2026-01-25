package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	"distributed/worker/internal/handler"
	"distributed/worker/internal/state"

	_ "distributed/worker/docs"
)

// @title        Distributed Config Worker API
// @version      1.0
// @description  Worker service for distributed configuration system. Receives configuration updates and proxies HTTP requests.
// @termsOfService http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8081
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the token
func main() {
	app := fiber.New()

	config := state.NewConfig()

	configHandler := handler.NewConfigHandler(config)
	hitHandler := handler.NewHitHandler(config)

	app.Post("/config", configHandler.Update)
	app.Get("/hit", hitHandler.Hit)

	// swagger
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	log.Fatal(app.Listen(":8081"))
}
