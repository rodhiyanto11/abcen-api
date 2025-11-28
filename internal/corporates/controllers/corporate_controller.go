package controllers

import (
	"net/http"
	"strconv"

	"abcen-api/helpers"
	"abcen-api/internal/corporates/models/dto"
	"abcen-api/internal/corporates/services"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CorporateController struct {
	corporateService services.CorporateServiceInterface
	logger           *zap.Logger
}

func NewCorporateController(
	corporateService services.CorporateServiceInterface,
	logger *zap.Logger,
) *CorporateController {
	return &CorporateController{
		corporateService: corporateService,
		logger:           logger,
	}
}

func (c *CorporateController) CreateCorporate(ctx *gin.Context) {
	var req dto.CreateCorporateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := helpers.Validate.Struct(req); err != nil {
		helpers.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	corporate, err := c.corporateService.CreateCorporate(ctx.Request.Context(), &req)
	if err != nil {
		c.logger.Error("Failed to create corporate", zap.Error(err))
		helpers.Error(ctx, http.StatusInternalServerError, "Failed to create corporate")
		return
	}

	helpers.Success(ctx, http.StatusCreated, corporate)
}

func (c *CorporateController) GetCorporateByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		helpers.Error(ctx, http.StatusBadRequest, "Invalid corporate ID")
		return
	}

	corporate, err := c.corporateService.GetCorporateByID(ctx.Request.Context(), uint(id))
	if err != nil {
		c.logger.Error("Failed to get corporate by ID", zap.Error(err))
		helpers.Error(ctx, http.StatusNotFound, err.Error())
		return
	}

	helpers.Success(ctx, http.StatusOK, corporate)
}

func (c *CorporateController) GetAllCorporates(ctx *gin.Context) {
	corporates, err := c.corporateService.GetAllCorporates(ctx.Request.Context())
	if err != nil {
		c.logger.Error("Failed to get all corporates", zap.Error(err))
		helpers.Error(ctx, http.StatusInternalServerError, "Failed to retrieve corporates")
		return
	}

	helpers.Success(ctx, http.StatusOK, corporates)
}

func (c *CorporateController) UpdateCorporate(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		helpers.Error(ctx, http.StatusBadRequest, "Invalid corporate ID")
		return
	}

	var req dto.UpdateCorporateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := helpers.Validate.Struct(req); err != nil {
		helpers.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	corporate, err := c.corporateService.UpdateCorporate(ctx.Request.Context(), uint(id), &req)
	if err != nil {
		c.logger.Error("Failed to update corporate", zap.Error(err))
		helpers.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.Success(ctx, http.StatusOK, corporate)
}

func (c *CorporateController) DeleteCorporate(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		helpers.Error(ctx, http.StatusBadRequest, "Invalid corporate ID")
		return
	}

	err = c.corporateService.DeleteCorporate(ctx.Request.Context(), uint(id))
	if err != nil {
		c.logger.Error("Failed to delete corporate", zap.Error(err))
		helpers.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.Success(ctx, http.StatusOK, nil)
}
