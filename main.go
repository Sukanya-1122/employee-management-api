package main

import (
	"log"

	"employee-management-api/config"
	"employee-management-api/models"
	"employee-management-api/routes"

	_ "employee-management-api/docs"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Employee Management API
// @version 1.0
// @description REST API for managing employees.
// @host localhost:8080
// @BasePath /
func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	config.ConnectDatabase()

	err := config.DB.AutoMigrate(&models.Employee{})
	if err != nil {
		log.Fatal("Database migration failed:", err)
	}

	router := gin.Default()

	routes.EmployeeRoutes(router)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Println("Employee Management API running on port 8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Server failed:", err)
	}
}