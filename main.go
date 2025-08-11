package main

import (
	"Events_api/routes"
	"Events_api/db"

	"github.com/gin-gonic/gin"
)

func main() {

	db.InitDB()

	server := gin.Default()

	routes.RegisterRoutes(server)
	server.Run(":8080") // localhost:80808
}
