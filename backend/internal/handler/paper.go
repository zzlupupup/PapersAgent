package handler

import (
	"errors"
	"net/http"
	"strconv"

	"papers-agent/backend/internal/middleware"
	"papers-agent/backend/internal/model"
	"papers-agent/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type PaperHandler struct {
	svc *service.PaperService
}

func NewPaperHandler(svc *service.PaperService) *PaperHandler {
	return &PaperHandler{svc: svc}
}

func (h *PaperHandler) Upload(c *gin.Context) {
	userID, _ := c.Get(middleware.KeyUserID)

	var req service.UploadPaperRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(err.Error()))
		return
	}

	paper, err := h.svc.Upload(req, userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.Success(paper))
}

func (h *PaperHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("invalid paper id"))
		return
	}

	paper, err := h.svc.GetPaper(uint(id))
	if err != nil {
		if errors.Is(err, service.ErrPaperNotFound) {
			c.JSON(http.StatusNotFound, model.Error(err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(paper))
}

func (h *PaperHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	papers, total, err := h.svc.ListPapers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"papers":    papers,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}))
}

func (h *PaperHandler) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, model.Error("query parameter 'q' is required"))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	papers, total, err := h.svc.SearchPapers(query, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"papers":    papers,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}))
}

func (h *PaperHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("invalid paper id"))
		return
	}

	if err := h.svc.DeletePaper(uint(id)); err != nil {
		if errors.Is(err, service.ErrPaperNotFound) {
			c.JSON(http.StatusNotFound, model.Error(err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, model.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{"message": "paper deleted"}))
}
