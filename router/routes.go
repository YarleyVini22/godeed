package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func setupRoutes(router *gin.Engine) {

	v1 := router.Group("/api/v1")
	{
		//CREATE - Create opening
		v1.POST("/opening", func(c *gin.Context) {

			c.JSON(http.StatusOK, gin.H{
				"message": "POST Opening",
			})

		})

		//READ - Show opening
		v1.GET("/opening", func(c *gin.Context) {

			c.JSON(http.StatusOK, gin.H{
				"message": "GET Opening",
			})

		})
		
		

		v1.PUT("/opening", func(c *gin.Context) {

			c.JSON(http.StatusOK, gin.H{
				"message": "PUT Opening",
			})

		})

		v1.DELETE("/opening", func(c *gin.Context) {

			c.JSON(http.StatusOK, gin.H{
				"message": "DELETE Opening",
			})

		})

		v1.GET("/openings", func(c *gin.Context) {

			c.JSON(http.StatusOK, gin.H{
				"message": "GET ALL Openings",
			})

		})

	}
}
