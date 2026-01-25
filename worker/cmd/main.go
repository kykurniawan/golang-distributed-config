package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"distributed/worker/internal/handler"
	"distributed/worker/internal/state"
)

func main() {
	app := fiber.New()

	config := state.NewConfig()

	configHandler := handler.NewConfigHandler(config)
	hitHandler := handler.NewHitHandler(config)

	app.Post("/config", configHandler.Update)
	app.Get("/hit", hitHandler.Hit)

	log.Fatal(app.Listen(":8081"))
}
