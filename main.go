package main

import (
	"project_1/db"
	"project_1/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDb()
	server := gin.Default()

	routes.RegisterRoutes(server)

	server.Run("localhost:8080")
}

