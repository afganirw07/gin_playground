package main

import (
	"net/http"

	userHandler "gin-playgroud/internal/user/hadler"
	userRepo "gin-playgroud/internal/user/repository"
	userService "gin-playgroud/internal/user/services"

	companyHandler "gin-playgroud/internal/company/hadler"
	companyRepo "gin-playgroud/internal/company/repository"
	companyService "gin-playgroud/internal/company/services"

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

	// User
	uRepo := userRepo.NewUserRepository(db)
	uService := userService.NewUserService(uRepo)
	uHandler := userHandler.NewUserHandler(uService)

	// Company
	cRepo := companyRepo.NewCompanyRepository(db)
	cService := companyService.NewCompanyService(cRepo)
	cHandler := companyHandler.NewCompanyHandler(cService)

	// User Routes
	r.GET("/users", uHandler.GetAllUsers)
	r.GET("/users/:id", uHandler.GetUserById)
	r.POST("/users", uHandler.CreateUser)
	r.PUT("/users/:id", uHandler.UpdateUser)
	r.DELETE("/users/:id", uHandler.DeleteUser)

	// Company Routes
	r.GET("/companies", cHandler.GetAllCompanies)
	r.GET("/companies/:id", cHandler.GetCompanyById)
	r.POST("/companies", cHandler.CreateCompany)
	r.PUT("/companies/:id", cHandler.UpdateCompany)
	r.DELETE("/companies/:id", cHandler.DeleteCompany)

	r.Run(":9000")
}
