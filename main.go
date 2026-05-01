package main

import "C"
import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/", func(c *gin.Context) {})
	C.JSON(http.StatusOK, gin.H{"message": "pong"})
	r.Run("8080")
}
