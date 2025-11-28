package repositories

import (
	"context"
	"errors"

	"abcen-api/database"
	"abcen-api/internal/departments/models/dao"

	"gorm.io/gorm"
)

type DepartmentRepository struct {
	db *database.DBWrapper
}

func NewDepartmentRepository(db *database.DBWrapper) *DepartmentRepository {
	return &DepartmentRepository{db: db}
}

func (r *DepartmentRepository) CreateDepartment(ctx context.Context, department *dao.Department) error {
	return r.db.DB.WithContext(ctx).Create(department).Error
}

func (r *DepartmentRepository) GetDepartmentByID(ctx context.Context, id uint) (*dao.Department, error) {
	var department dao.Department
	err := r.db.DB.WithContext(ctx).First(&department, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &department, nil
}

func (r *DepartmentRepository) GetAllDepartments(ctx context.Context) ([]dao.Department, error) {
	var departments []dao.Department
	err := r.db.DB.WithContext(ctx).Find(&departments).Error
	if err != nil {
		return nil, err
	}
	return departments, nil
}

func (r *DepartmentRepository) UpdateDepartment(ctx context.Context, department *dao.Department) error {
	return r.db.DB.WithContext(ctx).Save(department).Error
}

func (r *DepartmentRepository) DeleteDepartment(ctx context.Context, id uint) error {
	return r.db.DB.WithContext(ctx).Delete(&dao.Department{}, id).Error
}

func (r *DepartmentRepository) GetDepartmentsByCorporateID(ctx context.Context, corporateID uint) ([]dao.Department, error) {
	var departments []dao.Department
	err := r.db.DB.WithContext(ctx).Where("corporate_id = ?", corporateID).Find(&departments).Error
	if err != nil {
		return nil, err
	}
	return departments, nil
}
