package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ShowOpeningHandler(c *gin.Context) {
	// Implement the logic for reading an opening

	c.JSON(http.StatusOK, gin.H{
		"message": "GET Opening",
	})
}
