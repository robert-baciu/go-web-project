package handler

import (
	"net/http"

	"bitswap/middleware"
	"bitswap/model"
	"bitswap/service"

	"github.com/gin-gonic/gin"
)

type ListingHandler struct {
	svc *service.ListingService
}

func NewListingHandler(svc *service.ListingService) *ListingHandler {
	return &ListingHandler{svc: svc}
}

type createRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Price       *int   `json:"price" binding:"required"`
	Condition   string `json:"condition" binding:"required"`
}

type getByIDRequest struct {
	ID int `uri:"id" binding:"required,gt=0"`
}

type deleteRequest struct {
	ID int `uri:"id" binding:"required,gt=0"`
}

func (h *ListingHandler) Create(c *gin.Context) {
	var req createRequest
	if bindJSON(c, &req) {
		return
	}

	listing, err := h.svc.Create(c, model.Listing{
		Title:       req.Title,
		Description: req.Description,
		Price:       *req.Price,
		Condition:   req.Condition,
		UserID:      middleware.GetUserID(c),
	})
	if handleError(c, err) {
		return
	}

	c.JSON(http.StatusCreated, listing)
}

func (h *ListingHandler) GetByID(c *gin.Context) {
	var req getByIDRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	listing, err := h.svc.GetByID(c, req.ID)
	if handleError(c, err) {
		return
	}

	c.JSON(http.StatusOK, listing)
}

func (h *ListingHandler) Delete(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	userID := c.GetInt("userID")

	if err := h.svc.Delete(c.Request.Context(), req.ID, userID); handleError(c, err) {
		return
	}

	c.Status(http.StatusNoContent)
}
