package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"backend/internal/user/middleware"
	"backend/internal/user/service"
)

type IdeaController struct {
	ideaService *service.IdeaService
}

func NewIdeaController(ideaService *service.IdeaService) *IdeaController {
	return &IdeaController{ideaService: ideaService}
}

type createIdeaRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

func (ctrl *IdeaController) ListAll(c *gin.Context) {
	page, pageSize := parsePagination(c)

	ideas, total, err := ctrl.ideaService.ListAll(c.Request.Context(), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch ideas"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ideas":     ideas,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (ctrl *IdeaController) Create(c *gin.Context) {
	var req createIdeaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	userID, _ := c.Get(middleware.ContextUserIDKey)
	uid := userID.(uuid.UUID)

	idea, err := ctrl.ideaService.Create(c.Request.Context(), uid, req.Title, req.Description, req.Tags)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create idea"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"idea": idea})
}

func (ctrl *IdeaController) GetByID(c *gin.Context) {
	idea, err := ctrl.ideaService.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "idea not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"idea": idea})
}

func (ctrl *IdeaController) Delete(c *gin.Context) {
	userID, _ := c.Get(middleware.ContextUserIDKey)
	uid := userID.(uuid.UUID)

	if err := ctrl.ideaService.Delete(c.Request.Context(), c.Param("id"), uid); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "idea not found or not yours"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (ctrl *IdeaController) MyIdeas(c *gin.Context) {
	userID, _ := c.Get(middleware.ContextUserIDKey)
	uid := userID.(uuid.UUID)

	page, pageSize := parsePagination(c)

	ideas, total, err := ctrl.ideaService.ListByUserID(c.Request.Context(), uid, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch ideas"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ideas":     ideas,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func parsePagination(c *gin.Context) (page, pageSize int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ = strconv.Atoi(c.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return
}
