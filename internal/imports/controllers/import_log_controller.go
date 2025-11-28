package controllers

import (
	"abcen-api/helpers"
	"abcen-api/internal/imports/services"
	"github.com/gin-gonic/gin"
	"net/http"
)

type ImportLogController struct {
	service services.ImportLogServiceInterface
}

func NewImportLogController(service services.ImportLogServiceInterface) *ImportLogController {
	return &ImportLogController{service: service}
}

func (c *ImportLogController) ImportEmployees(ctx *gin.Context) {
	file, err := ctx.FormFile("file")
	if err != nil {
		helpers.Error(ctx, http.StatusBadRequest, "file is required")
		return
	}

	// Assuming the user is authenticated and the user's identifier is in the context.
	// Replace "user" with the actual key used to store the user's identifier.
	importedBy := ctx.GetString("user")
	if importedBy == "" {
		importedBy = "unknown"
	}

	if err := c.service.ImportEmployeesFromExcel(file, importedBy); err != nil {
		helpers.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.Success(ctx, http.StatusOK, nil)
}
