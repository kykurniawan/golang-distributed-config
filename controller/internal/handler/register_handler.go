package handler

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"distributed/controller/internal/model"
	"distributed/controller/internal/repository"
)

type RegisterHandler struct {
	agents *repository.AgentRepository
}

func NewRegisterHandler(agents *repository.AgentRepository) *RegisterHandler {
	return &RegisterHandler{agents: agents}
}

// Register godoc
// @Summary      Register Agent
// @Description  Registers a new agent and returns its ID and polling information.
// @Tags         Agent
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /register [post]
func (h *RegisterHandler) Register(c *fiber.Ctx) error {
	agent := &model.Agent{
		ID:        uuid.NewString(),
		CreatedAt: time.Now(),
	}

	if err := h.agents.Create(agent); err != nil {
		return fiber.ErrInternalServerError
	}

	return c.JSON(fiber.Map{
		"agent_id":              agent.ID,
		"poll_url":              "/config",
		"poll_interval_seconds": 30,
	})
}
