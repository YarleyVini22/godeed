package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func UpdateOpeningHandler(c *gin.Context) {
	// Implement the logic for updating an opening

	c.JSON(http.StatusOK, gin.H{
		"message": "PUT Opening",
	})
}
