package router

import (
	"github.com/YarleyVini22/godeed.git/handler"
	"github.com/gin-gonic/gin"
)

func setupRoutes(router *gin.Engine) {
	//Initializer Handler
	handler.InitHandler()

	v1 := router.Group("/api/v1")
	{
		//CREATE - Create opening
		v1.POST("/opening", handler.CreateOpeningHandler)

		//READ - Show opening
		v1.GET("/opening", handler.ShowOpeningHandler)

		v1.PUT("/opening", handler.UpdateOpeningHandler)

		v1.DELETE("/opening", handler.DeleteOpeningHandler)

		v1.GET("/openings", handler.ListOpeningsHandler)

	}
}
