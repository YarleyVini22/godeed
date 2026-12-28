package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateOpeningHandler(c *gin.Context) {
	// Implement the logic for creating an opening

	c.JSON(http.StatusOK, gin.H{
		"message": "POST Opening",
	})
}
