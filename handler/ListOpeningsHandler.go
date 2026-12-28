package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ListOpeningsHandler(c *gin.Context) {
	// Implement the logic for reading all openings

	c.JSON(http.StatusOK, gin.H{
		"message": "GET ALL Openings",
	})
}
