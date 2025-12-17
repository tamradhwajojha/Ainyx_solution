package handler

import (
	"fmt"
	"time"

	"ainyx-users/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type UserHandler struct {
	svc       service.UserService
	validate  *validator.Validate
	logger    *zap.Logger
}

func NewUserHandler(svc service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		svc:      svc,
		validate: validator.New(),
		logger:   logger,
	}
}

type createOrUpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	Dob  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req createOrUpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	if err := h.validate.Struct(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "dob must be in YYYY-MM-DD format")
	}

	user, err := h.svc.CreateUser(c.Context(), req.Name, dob)
	if err != nil {
		h.logger.Error("failed to create user", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to create user")
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":   user.ID,
		"name": user.Name,
		"dob":  user.Dob.Format("2006-01-02"),
	})
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return err
	}

	user, err := h.svc.GetUser(c.Context(), id)
	if err != nil {
		h.logger.Error("failed to get user", zap.Error(err))
		return fiber.NewError(fiber.StatusNotFound, "user not found")
	}

	return c.JSON(fiber.Map{
		"id":   user.ID,
		"name": user.Name,
		"dob":  user.Dob.Format("2006-01-02"),
		"age":  user.Age,
	})
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return err
	}

	var req createOrUpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	if err := h.validate.Struct(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "dob must be in YYYY-MM-DD format")
	}

	user, err := h.svc.UpdateUser(c.Context(), id, req.Name, dob)
	if err != nil {
		h.logger.Error("failed to update user", zap.Error(err))
		return fiber.NewError(fiber.StatusNotFound, "user not found")
	}

	return c.JSON(fiber.Map{
		"id":   user.ID,
		"name": user.Name,
		"dob":  user.Dob.Format("2006-01-02"),
	})
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return err
	}

	if err := h.svc.DeleteUser(c.Context(), id); err != nil {
		h.logger.Error("failed to delete user", zap.Error(err))
		return fiber.NewError(fiber.StatusNotFound, "user not found")
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	limit, offset, err := parsePagination(c)
	if err != nil {
		return err
	}

	users, err := h.svc.ListUsers(c.Context(), limit, offset)
	if err != nil {
		h.logger.Error("failed to list users", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to list users")
	}

	resp := make([]fiber.Map, 0, len(users))
	for _, u := range users {
		resp = append(resp, fiber.Map{
			"id":   u.ID,
			"name": u.Name,
			"dob":  u.Dob.Format("2006-01-02"),
			"age":  u.Age,
		})
	}

	return c.JSON(resp)
}

func parseIDParam(c *fiber.Ctx) (int64, error) {
	idParam := c.Params("id")
	var id int64
	_, err := fmt.Sscan(idParam, &id)
	if err != nil || id <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	return id, nil
}

func parsePagination(c *fiber.Ctx) (limit int32, offset int32, err error) {
	// Defaults: page=1, page_size=20
	page := int64(1)
	pageSize := int64(20)

	if p := c.Query("page"); p != "" {
		_, err = fmt.Sscan(p, &page)
		if err != nil || page < 1 {
			return 0, 0, fiber.NewError(fiber.StatusBadRequest, "invalid page")
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		_, err = fmt.Sscan(ps, &pageSize)
		if err != nil || pageSize < 1 || pageSize > 1000 {
			return 0, 0, fiber.NewError(fiber.StatusBadRequest, "invalid page_size")
		}
	}

	limit = int32(pageSize)
	offset = int32((page - 1) * pageSize)
	return limit, offset, nil
}


