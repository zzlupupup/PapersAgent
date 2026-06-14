package handler

import (
	"errors"
	"net/http"
	"strconv"

	"papers-agent/backend/internal/middleware"
	"papers-agent/backend/internal/model"
	"papers-agent/backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type UserHandler struct {
	svc *service.UserService
	log zerolog.Logger
}

func NewUserHandler(svc *service.UserService, log zerolog.Logger) *UserHandler {
	return &UserHandler{svc: svc, log: log}
}

// --- health / ping ---

func (h *UserHandler) Health(c *gin.Context) {
	h.log.Debug().Msg("health check")
	c.JSON(http.StatusOK, model.Success(gin.H{
		"status":  "ok",
		"service": "papers-agent-backend",
	}))
}

func (h *UserHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, model.APIResponse{
		Success: true,
		Data:    gin.H{"message": "pong"},
	})
}

// --- auth ---

func (h *UserHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(err.Error()))
		return
	}

	user, err := h.svc.Register(req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrUsernameTaken) || errors.Is(err, service.ErrEmailTaken) {
			status = http.StatusConflict
		}
		c.JSON(status, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.Success(user))
}

func (h *UserHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(err.Error()))
		return
	}

	token, user, err := h.svc.Login(req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrInvalidPassword) {
			status = http.StatusUnauthorized
		}
		c.JSON(status, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"token": token,
		"user":  user,
	}))
}

func (h *UserHandler) Profile(c *gin.Context) {
	userID, _ := c.Get(middleware.KeyUserID)

	user, err := h.svc.GetProfile(userID.(uint))
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, model.Error(err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(user))
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, _ := c.Get(middleware.KeyUserID)

	var req service.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(err.Error()))
		return
	}

	user, err := h.svc.UpdateProfile(userID.(uint), req)
	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, service.ErrUsernameTaken), errors.Is(err, service.ErrEmailTaken):
			status = http.StatusConflict
		case errors.Is(err, service.ErrUserNotFound):
			status = http.StatusNotFound
		}
		c.JSON(status, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(user))
}

// --- admin ---

func (h *UserHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	users, total, err := h.svc.ListUsers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"users":     users,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}))
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("invalid user id"))
		return
	}

	user, err := h.svc.GetProfile(uint(id))
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, model.Error(err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(user))
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("invalid user id"))
		return
	}

	var req service.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(err.Error()))
		return
	}

	user, err := h.svc.UpdateUser(uint(id), req)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, model.Error(err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(user))
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("invalid user id"))
		return
	}

	if err := h.svc.DeleteUser(uint(id)); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, model.Error(err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{"message": "user deleted"}))
}
