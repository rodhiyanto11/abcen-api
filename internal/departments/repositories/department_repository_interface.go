package repositories

import (
	"context"

	"abcen-api/internal/departments/models/dao"
)

type DepartmentRepositoryInterface interface {
	CreateDepartment(ctx context.Context, department *dao.Department) error
	GetDepartmentByID(ctx context.Context, id uint) (*dao.Department, error)
	GetAllDepartments(ctx context.Context) ([]dao.Department, error)
	UpdateDepartment(ctx context.Context, department *dao.Department) error
	DeleteDepartment(ctx context.Context, id uint) error
	GetDepartmentsByCorporateID(ctx context.Context, corporateID uint) ([]dao.Department, error)
}
