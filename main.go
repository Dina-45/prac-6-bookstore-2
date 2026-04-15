package main

import (
	"ginExample/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	handlers.RegisterRoutes(r)
	r.Run(":8080")
}
