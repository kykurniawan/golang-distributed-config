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

// Update godoc
// @Summary      Update Worker Configuration
// @Description  Updates the worker's target URL configuration. The worker will proxy requests to this URL.
// @Tags         Worker
// @Accept       json
// @Produce      json
// @Param        config  body      ConfigRequest  true  "Configuration to update"
// @Success      200     {object}  map[string]interface{}  "Returns status:ok"
// @Failure      400     {object}  string  "Bad Request - invalid JSON or missing URL field"
// @Security     BearerAuth
// @Router       /config [post]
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
