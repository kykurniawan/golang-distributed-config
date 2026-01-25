package handler

import (
	"distributed/worker/internal/state"
	"io"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type HitHandler struct {
	config *state.Config
}

func NewHitHandler(config *state.Config) *HitHandler {
	return &HitHandler{config: config}
}

func (h *HitHandler) Hit(c *fiber.Ctx) error {
	if h.config.IsEmpty() {
		return fiber.NewError(
			fiber.StatusServiceUnavailable,
			"worker not configured",
		)
	}

	resp, err := http.Get(h.config.Get())
	if err != nil {
		return fiber.ErrBadGateway
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fiber.ErrBadGateway
	}

	c.Status(resp.StatusCode)
	return c.Send(body)
}
