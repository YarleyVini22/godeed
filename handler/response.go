package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func sendErrorResponse(c *gin.Context, statusCode int, message string) {
	c.Header("Content-type", "application/json")
	c.JSON(statusCode, gin.H{
		"error":      message,
		"statusCode": statusCode,
	})
}

func sendSuccessResponse(c *gin.Context, op string, data interface{}) {
	c.Header("Content-type", "application/json")
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("operation from handler: %s successful", op),
		"data":    data,
	})

}
