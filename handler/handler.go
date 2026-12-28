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

func ShowOpeningHandler(c *gin.Context) {
	// Implement the logic for reading an opening

	c.JSON(http.StatusOK, gin.H{
		"message": "GET Opening",
	})
}
func ListOpeningsHandler(c *gin.Context) {
	// Implement the logic for reading all openings

	c.JSON(http.StatusOK, gin.H{
		"message": "GET ALL Openings",
	})
}
func UpdateOpeningHandler(c *gin.Context) {
	// Implement the logic for updating an opening

	c.JSON(http.StatusOK, gin.H{
		"message": "PUT Opening",
	})
}

func DeleteOpeningHandler(c *gin.Context) {
	// Implement the logic for deleting an opening

	c.JSON(http.StatusOK, gin.H{
		"message": "DELETE Opening",
	})
}

