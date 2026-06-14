package handler

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/srikar-vidya/go-user-api/internal/logger"
	"github.com/srikar-vidya/go-user-api/internal/models"
	"github.com/srikar-vidya/go-user-api/internal/service"
)

type UserHandler struct {
	svc      *service.UserService
	validate *validator.Validate
}

func NewUserHandler(
	svc *service.UserService,
) *UserHandler {

	return &UserHandler{
		svc:      svc,
		validate: validator.New(),
	}
}

func (h *UserHandler) CreateUser(
	c *fiber.Ctx,
) error {

	var req models.CreateUserRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(
			fiber.Map{
				"error": "invalid request",
			},
		)
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(400).JSON(
			fiber.Map{
				"error": err.Error(),
			},
		)
	}

	user, err := h.svc.CreateUser(
		c.Context(),
		req,
	)

	if err != nil {
		return c.Status(500).JSON(
			fiber.Map{
				"error": err.Error(),
			},
		)
	}

	logger.Log.Info(
		"User created",
		zap.Int32("id", user.ID),
		zap.String("name", user.Name),
	)

	return c.Status(201).JSON(user)
}

func (h *UserHandler) GetUser(
	c *fiber.Ctx,
) error {

	id, err := strconv.Atoi(
		c.Params("id"),
	)

	if err != nil {
		return c.Status(400).JSON(
			fiber.Map{
				"error": "invalid id",
			},
		)
	}

	user, err := h.svc.GetUser(
		c.Context(),
		int32(id),
	)

	if err != nil {
		return c.Status(404).JSON(
			fiber.Map{
				"error": "user not found",
			},
		)
	}

	return c.JSON(user)
}

func (h *UserHandler) UpdateUser(
	c *fiber.Ctx,
) error {

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(
			fiber.Map{"error": "invalid id"},
		)
	}

	var req models.UpdateUserRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(
			fiber.Map{"error": "invalid request"},
		)
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(400).JSON(
			fiber.Map{"error": err.Error()},
		)
	}

	user, err := h.svc.UpdateUser(
		c.Context(),
		int32(id),
		req,
	)

	if err != nil {
		return c.Status(500).JSON(
			fiber.Map{"error": err.Error()},
		)
	}

	logger.Log.Info(
		"User updated",
		zap.Int32("id", user.ID),
		zap.String("name", user.Name),
	)

	return c.JSON(user)
}

func (h *UserHandler) DeleteUser(
	c *fiber.Ctx,
) error {

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(
			fiber.Map{
				"error": "invalid id",
			},
		)
	}

	err = h.svc.DeleteUser(
		c.Context(),
		int32(id),
	)

	if err != nil {
		return c.Status(500).JSON(
			fiber.Map{
				"error": err.Error(),
			},
		)
	}

	logger.Log.Info(
		"User deleted",
		zap.Int32("id", int32(id)),
	)

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) ListUsers(
	c *fiber.Ctx,
) error {

	users, err := h.svc.ListUsers(
		c.Context(),
	)

	if err != nil {
		return c.Status(500).JSON(
			fiber.Map{
				"error": err.Error(),
			},
		)
	}

	return c.JSON(users)
}
