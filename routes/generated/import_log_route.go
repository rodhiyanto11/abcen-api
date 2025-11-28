package generated

import (
	"abcen-api/internal/imports/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterImportLogRoutes(router *gin.RouterGroup, controller *controllers.ImportLogController) {
	importRoutes := router.Group("/import")
	{
		importRoutes.POST("/employees", controller.ImportEmployees)
	}
}
