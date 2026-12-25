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

type errorMapping struct {
	err    error
	status int
}

var errorTable = []errorMapping{
	// 400
	{ErrInvalidRequestBody, http.StatusBadRequest},
	{service.ErrInvalidName, http.StatusBadRequest},
	{service.ErrInvalidEmail, http.StatusBadRequest},
	{service.ErrInvalidPassword, http.StatusBadRequest},

	// 401
	{service.ErrIncorrectPassword, http.StatusUnauthorized},

	// 404???
	{repository.ErrUserNotFound, http.StatusNotFound},

	// 409
	{repository.ErrEmailAlreadyInUse, http.StatusConflict},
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
