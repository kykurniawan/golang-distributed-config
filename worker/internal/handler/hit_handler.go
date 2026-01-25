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

// Hit godoc
// @Summary      Proxy HTTP Request
// @Description  Proxies an HTTP GET request to the configured target URL. Returns 503 if worker is not configured.
// @Tags         Worker
// @Produce      */*
// @Success      200     {string}  string  "Proxied response from target URL"
// @Failure      502     {object}  string  "Bad Gateway - failed to reach target URL"
// @Failure      503     {object}  string  "Service Unavailable - worker not configured"
// @Security     BearerAuth
// @Router       /hit [get]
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
