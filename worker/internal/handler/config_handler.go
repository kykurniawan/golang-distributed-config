package handler

import (
	"distributed/worker/internal/state"
	"log"

	"github.com/gofiber/fiber/v2"
)

type ConfigHandler struct {
	config *state.Config
}

func NewConfigHandler(config *state.Config) *ConfigHandler {
	return &ConfigHandler{config: config}
}

type ConfigRequest struct {
	URL string `json:"url"`
}

func (h *ConfigHandler) Update(c *fiber.Ctx) error {
	var req ConfigRequest
	if err := c.BodyParser(&req); err != nil || req.URL == "" {
		return fiber.ErrBadRequest
	}

	h.config.Set(req.URL)
	log.Println("Worker config updated:", req.URL)

	return c.JSON(fiber.Map{
		"status": "ok",
	})
}
