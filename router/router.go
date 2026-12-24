package router

import "github.com/gin-gonic/gin"

func Initialize() {

	//initialize router
	router := gin.Default()

	//initialize routes
	setupRoutes(router)

	//run the server on port 8080
	router.Run(":8080") // listens on 0.0.0.0:8080 by default

}
