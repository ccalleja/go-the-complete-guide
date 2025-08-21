package main

import (
	"Rest_API/db"
	"Rest_API/routes"
	"github.com/gin-gonic/gin"
)

// Go has an inbuilt basic HTTP package but GIN is more powerful
func main() {
	db.InitDB()
	server := gin.Default()
	routes.RegisterRoutes(server)
	server.Run(":8080")
}
