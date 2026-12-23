package router

import "github.com/gin-gonic/gin"

func Initialize() {

	//inicializa o router utilizando as configurações padrão do Gin
	router := gin.Default()

	//define a rota GET /ping que retorna um JSON com a mensagem "pong"
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	//inicia o servidor HTTP na porta 8080
	router.Run(":8080") // listens on 0.0.0.0:8080 by default

}
