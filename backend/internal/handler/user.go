package handler

import (
	"errors"
	"strconv"

	"papers-agent/backend/internal/middleware"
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
	OK(c, gin.H{
		"status":  "ok",
		"service": "papers-agent-backend",
	})
}

func (h *UserHandler) Ping(c *gin.Context) {
	OK(c, gin.H{"message": "pong"})
}

// --- auth ---

func (h *UserHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err.Error())
		return
	}

	user, err := h.svc.Register(req)
	if err != nil {
		if errors.Is(err, service.ErrUsernameTaken) || errors.Is(err, service.ErrEmailTaken) {
			Conflict(c, err.Error())
			return
		}
		InternalError(c, err.Error())
		return
	}

	Created(c, user)
}

func (h *UserHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err.Error())
		return
	}

	token, user, err := h.svc.Login(req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidPassword) {
			Unauthorized(c, err.Error())
			return
		}
		InternalError(c, err.Error())
		return
	}

	OK(c, gin.H{
		"token": token,
		"user":  user,
	})
}

func (h *UserHandler) Profile(c *gin.Context) {
	userID, _ := c.Get(middleware.KeyUserID)

	user, err := h.svc.GetProfile(userID.(uint))
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			NotFound(c, err.Error())
			return
		}
		InternalError(c, err.Error())
		return
	}

	OK(c, user)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, _ := c.Get(middleware.KeyUserID)

	var req service.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err.Error())
		return
	}

	user, err := h.svc.UpdateProfile(userID.(uint), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUsernameTaken), errors.Is(err, service.ErrEmailTaken):
			Conflict(c, err.Error())
		case errors.Is(err, service.ErrUserNotFound):
			NotFound(c, err.Error())
		default:
			InternalError(c, err.Error())
		}
		return
	}

	OK(c, user)
}

// --- admin ---

func (h *UserHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	users, total, err := h.svc.ListUsers(page, pageSize)
	if err != nil {
		InternalError(c, err.Error())
		return
	}

	OK(c, gin.H{
		"users":     users,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		BadRequest(c, "invalid user id")
		return
	}

	user, err := h.svc.GetProfile(uint(id))
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			NotFound(c, err.Error())
			return
		}
		InternalError(c, err.Error())
		return
	}

	OK(c, user)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		BadRequest(c, "invalid user id")
		return
	}

	var req service.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, err.Error())
		return
	}

	user, err := h.svc.UpdateUser(uint(id), req)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			NotFound(c, err.Error())
			return
		}
		InternalError(c, err.Error())
		return
	}

	OK(c, user)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		BadRequest(c, "invalid user id")
		return
	}

	if err := h.svc.DeleteUser(uint(id)); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			NotFound(c, err.Error())
			return
		}
		InternalError(c, err.Error())
		return
	}

	OK(c, gin.H{"message": "user deleted"})
}
