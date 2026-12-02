package main

import (
	"example-api/handlers"
	"os"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	api := router.Group("/api/v1")
	{
		api.GET("/users", handlers.GetUsers)
		api.GET("/users/:id", handlers.GetUserByID)
		api.GET("/instance", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"instance": os.Getenv("INSTANCE_NAME"),
			})
		})
	}

	router.Run(":3300")
}
