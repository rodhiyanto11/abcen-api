package generated

import (
	"abcen-api/internal/corporates/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterCorporateRoutes(router *gin.RouterGroup, corporateController *controllers.CorporateController) {
	corporateRoutes := router.Group("/corporates")
	{
		corporateRoutes.POST("/", corporateController.CreateCorporate)
		corporateRoutes.GET("/:id", corporateController.GetCorporateByID)
		corporateRoutes.GET("/", corporateController.GetAllCorporates)
		corporateRoutes.PUT("/:id", corporateController.UpdateCorporate)
		corporateRoutes.DELETE("/:id", corporateController.DeleteCorporate)
	}
}
