package handler

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"

	"distributed/controller/internal/model"
	"distributed/controller/internal/repository"
)

type ConfigHandler struct {
	configs *repository.ConfigRepository
}

func NewConfigHandler(configs *repository.ConfigRepository) *ConfigHandler {
	return &ConfigHandler{configs: configs}
}

type ConfigRequest struct {
	URL string `json:"url"`
}

// Update godoc
// @Summary      Update Configuration
// @Description  Updates the configuration with a new URL.
// @Tags         Configuration
// @Accept       json
// @Produce      json
// @Param        config  body      ConfigRequest  true  "Configuration to update"
// @Success      200     {object}  map[string]interface{}
// @Failure      400     {object}  string
// @Failure      500     {object}  string
// @Security     BearerAuth
// @Router       /config [post]
func (h *ConfigHandler) Update(c *fiber.Ctx) error {
	var req ConfigRequest
	if err := c.BodyParser(&req); err != nil || req.URL == "" {
		return fiber.ErrBadRequest
	}

	latest, _ := h.configs.GetLatest()
	var nextVersion int64 = 1
	if latest != nil {
		nextVersion = latest.Version + 1
	}

	cfg := &model.Configuration{
		Version:   nextVersion,
		URL:       req.URL,
		CreatedAt: time.Now(),
	}

	if err := h.configs.Create(cfg); err != nil {
		return fiber.ErrInternalServerError
	}

	return c.JSON(fiber.Map{
		"version": cfg.Version,
	})
}

// Get godoc
// @Summary      Get Configuration
// @Description  Get the latest configuration.
// @Tags         Configuration
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  string
// @Failure      500  {object}  string
// @Security     BearerAuth
// @Router       /config [get]
func (h *ConfigHandler) Get(c *fiber.Ctx) error {
	cfg, err := h.configs.GetLatest()
	if err != nil {
		return fiber.ErrInternalServerError
	}
	if cfg == nil {
		return fiber.ErrNotFound
	}

	etag := fmt.Sprintf(`"v%d"`, cfg.Version)

	if match := c.Get("If-None-Match"); match == etag {
		return c.SendStatus(fiber.StatusNotModified)
	}

	c.Set("ETag", etag)

	return c.JSON(fiber.Map{
		"version": cfg.Version,
		"url":     cfg.URL,
	})
}
