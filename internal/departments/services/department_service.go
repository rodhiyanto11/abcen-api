package services

import (
	"context"
	"errors"

	"abcen-api/hooks"
	"abcen-api/internal/departments/models/dao"
	"abcen-api/internal/departments/models/dto"
	"abcen-api/internal/departments/repositories"
)

type DepartmentService struct {
	departmentRepo repositories.DepartmentRepositoryInterface
	hookManager    *hooks.HookManager
}

func NewDepartmentService(departmentRepo repositories.DepartmentRepositoryInterface, hookManager *hooks.HookManager) *DepartmentService {
	return &DepartmentService{
		departmentRepo: departmentRepo,
		hookManager:    hookManager,
	}
}

func (s *DepartmentService) CreateDepartment(ctx context.Context, req *dto.CreateDepartmentRequest) (*dao.Department, error) {
	department := &dao.Department{
		CorporateID: req.CorporateID,
		Name:        req.Name,
	}

	// Example of using a pre-hook
	if err := s.hookManager.ExecutePreCreateHooks(ctx, "department_create", department); err != nil {
		return nil, err
	}

	err := s.departmentRepo.CreateDepartment(ctx, department)

	// Example of using a post-hook
	if postHookErr := s.hookManager.ExecutePostCreateHooks(ctx, "department_create", department, err); postHookErr != nil {
		return nil, postHookErr
	}

	if err != nil {
		return nil, err
	}
	return department, nil
}

func (s *DepartmentService) GetDepartmentByID(ctx context.Context, id uint) (*dao.Department, error) {
	department, err := s.departmentRepo.GetDepartmentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if department == nil {
		return nil, errors.New("department not found")
	}
	return department, nil
}

func (s *DepartmentService) GetAllDepartments(ctx context.Context) ([]dao.Department, error) {
	return s.departmentRepo.GetAllDepartments(ctx)
}

func (s *DepartmentService) UpdateDepartment(ctx context.Context, id uint, req *dto.UpdateDepartmentRequest) (*dao.Department, error) {
	department, err := s.departmentRepo.GetDepartmentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if department == nil {
		return nil, errors.New("department not found")
	}

	department.CorporateID = req.CorporateID
	department.Name = req.Name

	// Example of using a pre-hook
	if err := s.hookManager.ExecutePreUpdateHooks(ctx, "department_update", department); err != nil {
		return nil, err
	}

	err = s.departmentRepo.UpdateDepartment(ctx, department)

	// Example of using a post-hook
	if postHookErr := s.hookManager.ExecutePostUpdateHooks(ctx, "department_update", department, err); postHookErr != nil {
		return nil, postHookErr
	}

	if err != nil {
		return nil, err
	}
	return department, nil
}

func (s *DepartmentService) DeleteDepartment(ctx context.Context, id uint) error {
	department, err := s.departmentRepo.GetDepartmentByID(ctx, id)
	if err != nil {
		return err
	}
	if department == nil {
		return errors.New("department not found")
	}

	// Example of using a pre-hook
	if err := s.hookManager.ExecutePreDeleteHooks(ctx, "department_delete", department); err != nil {
		return err
	}

	err = s.departmentRepo.DeleteDepartment(ctx, id)

	// Example of using a post-hook
	if postHookErr := s.hookManager.ExecutePostDeleteHooks(ctx, "department_delete", department, err); postHookErr != nil {
		return postHookErr
	}

	return err
}

func (s *DepartmentService) GetDepartmentsByCorporateID(ctx context.Context, corporateID uint) ([]dao.Department, error) {
	return s.departmentRepo.GetDepartmentsByCorporateID(ctx, corporateID)
}
