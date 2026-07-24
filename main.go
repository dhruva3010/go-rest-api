package main

import (
	"example.com/events-api/db"
	"example.com/events-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB() // init database
	server := gin.Default()
	routes.RegisterRoutes(server)

	server.Run(":8080") // localhost:8080
}
