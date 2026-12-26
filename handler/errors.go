package handler

import (
	"errors"
	"log"
	"net/http"

	"bitswap/repository"
	"bitswap/service"

	"github.com/gin-gonic/gin"
)

var ErrInvalidRequestBody = errors.New("invalid request body")

type handlerError struct {
	err    error
	status int
}

var errorTable = []handlerError{
	// 400
	{ErrInvalidRequestBody, http.StatusBadRequest},
	{service.ErrInvalidField, http.StatusBadRequest},

	// 401
	{service.ErrIncorrectPassword, http.StatusUnauthorized},

	// 403
	{service.ErrForbidden, http.StatusForbidden},

	// 404
	{repository.ErrNotFound, http.StatusNotFound},

	// 409
	{service.ErrEmailAlreadyInUse, http.StatusConflict},
	{repository.ErrDuplicateField, http.StatusConflict},
}

func handleError(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}

	for _, curr := range errorTable {
		if errors.Is(err, curr.err) {
			c.JSON(curr.status, gin.H{"error": err.Error()})
			return true
		}
	}

	log.Printf("unexpected error on %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	return true
}

func bindJSON(c *gin.Context, obj any) bool {
	if c.ShouldBindJSON(obj) != nil {
		handleError(c, ErrInvalidRequestBody)
		return true
	}
	return false
}
