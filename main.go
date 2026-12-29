package main

import (
	"github.com/YarleyVini22/godeed.git/config"
	"github.com/YarleyVini22/godeed.git/router"
)

var (
	logger *config.Logger
)

func main() {
	logger = config.GetLoggeer("main")

	//Initialize configs
	err := config.Init()
	if err != nil {
		logger.Error("Error initializing configs: %v", err)

		return
	}

	//inicializa as rotas do servidor HTTP
	router.Initialize()
}
