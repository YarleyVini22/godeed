package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func DeleteOpeningHandler(c *gin.Context) {
	// Implement the logic for deleting an opening

	c.JSON(http.StatusOK, gin.H{
		"message": "DELETE Opening",
	})
}
