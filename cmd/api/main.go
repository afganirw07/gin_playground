package main

import (
	"gin-playgroud/pkg/database"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message" : "Hello Mas Afgan",
		})
	})

	database.Connection()
	r.Run(":9000")
}