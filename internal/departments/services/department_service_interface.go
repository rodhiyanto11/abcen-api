package services

import (
	"context"

	"abcen-api/internal/departments/models/dao"
	"abcen-api/internal/departments/models/dto"
)

type DepartmentServiceInterface interface {
	CreateDepartment(ctx context.Context, req *dto.CreateDepartmentRequest) (*dao.Department, error)
	GetDepartmentByID(ctx context.Context, id uint) (*dao.Department, error)
	GetAllDepartments(ctx context.Context) ([]dao.Department, error)
	UpdateDepartment(ctx context.Context, id uint, req *dto.UpdateDepartmentRequest) (*dao.Department, error)
	DeleteDepartment(ctx context.Context, id uint) error
	GetDepartmentsByCorporateID(ctx context.Context, corporateID uint) ([]dao.Department, error)
}
