package services

import (
	"context"
	"errors"
	"testing"

	mock_hooks "abcen-api/hooks/mocks"
	"abcen-api/internal/departments/models/dao"
	"abcen-api/internal/departments/models/dto"
	mock_repositories "abcen-api/internal/departments/services/mocks"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestDepartmentService_CreateDepartment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockDepartmentRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewDepartmentService(mockRepo, mockHookManager)

	req := &dto.CreateDepartmentRequest{CorporateID: 1, Name: "New Department"}
	expectedDepartment := &dao.Department{ID: 1, CorporateID: 1, Name: "New Department"}

	mockRepo.EXPECT().CreateDepartment(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, department *dao.Department) error {
			department.ID = expectedDepartment.ID
			return nil
		},
	).Times(1)

	department, err := service.CreateDepartment(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, department)
	assert.Equal(t, expectedDepartment.Name, department.Name)
	assert.Equal(t, expectedDepartment.ID, department.ID)
}

func TestDepartmentService_GetDepartmentByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockDepartmentRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewDepartmentService(mockRepo, mockHookManager)

	expectedDepartment := &dao.Department{ID: 1, CorporateID: 1, Name: "Existing Department"}

	mockRepo.EXPECT().GetDepartmentByID(gomock.Any(), uint(1)).Return(expectedDepartment, nil).Times(1)

	department, err := service.GetDepartmentByID(context.Background(), 1)
	assert.NoError(t, err)
	assert.NotNil(t, department)
	assert.Equal(t, expectedDepartment.Name, department.Name)
}

func TestDepartmentService_GetDepartmentByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockDepartmentRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewDepartmentService(mockRepo, mockHookManager)

	mockRepo.EXPECT().GetDepartmentByID(gomock.Any(), uint(999)).Return(nil, nil).Times(1)

	department, err := service.GetDepartmentByID(context.Background(), 999)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "department not found")
	assert.Nil(t, department)
}

func TestDepartmentService_GetAllDepartments(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockDepartmentRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewDepartmentService(mockRepo, mockHookManager)

	expectedDepartments := []dao.Department{
		{ID: 1, CorporateID: 1, Name: "Department 1"},
		{ID: 2, CorporateID: 1, Name: "Department 2"},
	}

	mockRepo.EXPECT().GetAllDepartments(gomock.Any()).Return(expectedDepartments, nil).Times(1)

	departments, err := service.GetAllDepartments(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, departments)
	assert.Len(t, departments, 2)
	assert.Equal(t, expectedDepartments[0].Name, departments[0].Name)
}

func TestDepartmentService_UpdateDepartment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockDepartmentRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewDepartmentService(mockRepo, mockHookManager)

	req := &dto.UpdateDepartmentRequest{CorporateID: 1, Name: "Updated Department"}
	existingDepartment := &dao.Department{ID: 1, CorporateID: 1, Name: "Old Department"}
	updatedDepartment := &dao.Department{ID: 1, CorporateID: 1, Name: "Updated Department"}

	mockRepo.EXPECT().GetDepartmentByID(gomock.Any(), uint(1)).Return(existingDepartment, nil).Times(1)
	mockRepo.EXPECT().UpdateDepartment(gomock.Any(), gomock.Any()).Return(nil).Times(1)

	department, err := service.UpdateDepartment(context.Background(), 1, req)
	assert.NoError(t, err)
	assert.NotNil(t, department)
	assert.Equal(t, updatedDepartment.Name, department.Name)
}

func TestDepartmentService_UpdateDepartment_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockDepartmentRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewDepartmentService(mockRepo, mockHookManager)

	req := &dto.UpdateDepartmentRequest{CorporateID: 1, Name: "Updated Department"}

	mockRepo.EXPECT().GetDepartmentByID(gomock.Any(), uint(999)).Return(nil, nil).Times(1)

	department, err := service.UpdateDepartment(context.Background(), 999, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "department not found")
	assert.Nil(t, department)
}

func TestDepartmentService_DeleteDepartment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockDepartmentRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewDepartmentService(mockRepo, mockHookManager)

	existingDepartment := &dao.Department{ID: 1, CorporateID: 1, Name: "Department to Delete"}

	mockRepo.EXPECT().GetDepartmentByID(gomock.Any(), uint(1)).Return(existingDepartment, nil).Times(1)
	mockRepo.EXPECT().DeleteDepartment(gomock.Any(), uint(1)).Return(nil).Times(1)

	err := service.DeleteDepartment(context.Background(), 1)
	assert.NoError(t, err)
}

func TestDepartmentService_DeleteDepartment_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockDepartmentRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewDepartmentService(mockRepo, mockHookManager)

	mockRepo.EXPECT().GetDepartmentByID(gomock.Any(), uint(999)).Return(nil, nil).Times(1)

	err := service.DeleteDepartment(context.Background(), 999)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "department not found")
}

func TestDepartmentService_GetDepartmentsByCorporateID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockDepartmentRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewDepartmentService(mockRepo, mockHookManager)

	expectedDepartments := []dao.Department{
		{ID: 1, CorporateID: 1, Name: "Department 1"},
		{ID: 2, CorporateID: 1, Name: "Department 2"},
	}

	mockRepo.EXPECT().GetDepartmentsByCorporateID(gomock.Any(), uint(1)).Return(expectedDepartments, nil).Times(1)

	departments, err := service.GetDepartmentsByCorporateID(context.Background(), 1)
	assert.NoError(t, err)
	assert.NotNil(t, departments)
	assert.Len(t, departments, 2)
	assert.Equal(t, expectedDepartments[0].Name, departments[0].Name)
}

func TestDepartmentService_CreateDepartment_HookFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockDepartmentRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Keep mock for HookFailure test

	service := NewDepartmentService(mockRepo, mockHookManager)

	req := &dto.CreateDepartmentRequest{CorporateID: 1, Name: "Department with Hook Failure"}

	mockHookManager.EXPECT().ExecutePreCreateHooks(gomock.Any(), "department_create", gomock.Any()).Return(errors.New("pre-hook failed")).Times(1)

	department, err := service.CreateDepartment(context.Background(), req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "pre-hook failed")
	assert.Nil(t, department)
}
