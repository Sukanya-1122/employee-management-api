package routes

import (
	"employee-management-api/controllers"

	"github.com/gin-gonic/gin"
)

func EmployeeRoutes(router *gin.Engine) {
	employees := router.Group("/api/employees")
	{
		employees.POST("/", controllers.CreateEmployee)
		employees.GET("/", controllers.GetEmployees)
		employees.GET("/:id", controllers.GetEmployeeByID)
		employees.PUT("/:id", controllers.UpdateEmployee)
		employees.DELETE("/:id", controllers.DeleteEmployee)
	}
}