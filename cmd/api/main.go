package main

import (
	"net/http"

	"gin-playgroud/internal/user/hadler"
	"gin-playgroud/internal/user/repository"
	"gin-playgroud/internal/user/services"
	"gin-playgroud/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello Mas Afgan",
		})
	})

	db := database.Connection()

	// depensi users
	userRepo := repository.NewUserRepository(db)
	userService := services.NewUserService(userRepo)
	userHandler := hadler.NewUserHandler(userService)

	// users routes
	r.GET("/users", userHandler.GetAllUsers)
	r.GET("/users/:id", userHandler.GetUserById)
	r.POST("/users", userHandler.CreateUser)
	r.PUT("/users/:id", userHandler.UpdateUser)
	r.DELETE("/users/:id", userHandler.DeleteUser)

	r.Run(":9000")
}