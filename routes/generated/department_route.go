package generated

import (
	"abcen-api/internal/departments/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterDepartmentRoutes(router *gin.RouterGroup, departmentController *controllers.DepartmentController) {
	departmentRoutes := router.Group("/departments")
	{
		departmentRoutes.POST("/", departmentController.CreateDepartment)
		departmentRoutes.GET("/:id", departmentController.GetDepartmentByID)
		departmentRoutes.GET("/", departmentController.GetAllDepartments)
		departmentRoutes.PUT("/:id", departmentController.UpdateDepartment)
		departmentRoutes.DELETE("/:id", departmentController.DeleteDepartment)
		departmentRoutes.GET("/corporate/:corporateID", departmentController.GetDepartmentsByCorporateID)
	}
}
