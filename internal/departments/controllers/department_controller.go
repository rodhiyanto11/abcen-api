package controllers

import (
	"net/http"
	"strconv"

	"abcen-api/helpers"
	"abcen-api/internal/departments/models/dto"
	"abcen-api/internal/departments/services"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type DepartmentController struct {
	departmentService services.DepartmentServiceInterface
	logger            *zap.Logger
}

func NewDepartmentController(
	departmentService services.DepartmentServiceInterface,
	logger *zap.Logger,
) *DepartmentController {
	return &DepartmentController{
		departmentService: departmentService,
		logger:            logger,
	}
}

func (c *DepartmentController) CreateDepartment(ctx *gin.Context) {
	var req dto.CreateDepartmentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := helpers.Validate.Struct(req); err != nil {
		helpers.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	department, err := c.departmentService.CreateDepartment(ctx.Request.Context(), &req)
	if err != nil {
		c.logger.Error("Failed to create department", zap.Error(err))
		helpers.Error(ctx, http.StatusInternalServerError, "Failed to create department")
		return
	}

	helpers.Success(ctx, http.StatusCreated, department)
}

func (c *DepartmentController) GetDepartmentByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		helpers.Error(ctx, http.StatusBadRequest, "Invalid department ID")
		return
	}

	department, err := c.departmentService.GetDepartmentByID(ctx.Request.Context(), uint(id))
	if err != nil {
		c.logger.Error("Failed to get department by ID", zap.Error(err))
		helpers.Error(ctx, http.StatusNotFound, err.Error())
		return
	}

	helpers.Success(ctx, http.StatusOK, department)
}

func (c *DepartmentController) GetAllDepartments(ctx *gin.Context) {
	departments, err := c.departmentService.GetAllDepartments(ctx.Request.Context())
	if err != nil {
		c.logger.Error("Failed to get all departments", zap.Error(err))
		helpers.Error(ctx, http.StatusInternalServerError, "Failed to retrieve departments")
		return
	}

	helpers.Success(ctx, http.StatusOK, departments)
}

func (c *DepartmentController) UpdateDepartment(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		helpers.Error(ctx, http.StatusBadRequest, "Invalid department ID")
		return
	}

	var req dto.UpdateDepartmentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := helpers.Validate.Struct(req); err != nil {
		helpers.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	department, err := c.departmentService.UpdateDepartment(ctx.Request.Context(), uint(id), &req)
	if err != nil {
		c.logger.Error("Failed to update department", zap.Error(err))
		helpers.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.Success(ctx, http.StatusOK, department)
}

func (c *DepartmentController) DeleteDepartment(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		helpers.Error(ctx, http.StatusBadRequest, "Invalid department ID")
		return
	}

	err = c.departmentService.DeleteDepartment(ctx.Request.Context(), uint(id))
	if err != nil {
		c.logger.Error("Failed to delete department", zap.Error(err))
		helpers.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	helpers.Success(ctx, http.StatusOK, nil)
}

func (c *DepartmentController) GetDepartmentsByCorporateID(ctx *gin.Context) {
	corporateIDStr := ctx.Param("corporateID")
	corporateID, err := strconv.ParseUint(corporateIDStr, 10, 64)
	if err != nil {
		helpers.Error(ctx, http.StatusBadRequest, "Invalid corporate ID")
		return
	}

	departments, err := c.departmentService.GetDepartmentsByCorporateID(ctx.Request.Context(), uint(corporateID))
	if err != nil {
		c.logger.Error("Failed to get departments by corporate ID", zap.Error(err))
		helpers.Error(ctx, http.StatusInternalServerError, "Failed to retrieve departments")
		return
	}

	helpers.Success(ctx, http.StatusOK, departments)
}
