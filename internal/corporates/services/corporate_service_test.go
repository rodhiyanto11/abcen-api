package services

import (
	"context"
	"errors"
	"testing"

	mock_hooks "abcen-api/hooks/mocks"
	"abcen-api/internal/corporates/models/dao"
	"abcen-api/internal/corporates/models/dto"
	mock_repositories "abcen-api/internal/corporates/services/mocks"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestCorporateService_CreateCorporate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockCorporateRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewCorporateService(mockRepo, mockHookManager)

	req := &dto.CreateCorporateRequest{Name: "New Corporate"}
	expectedCorporate := &dao.Corporate{ID: 1, Name: "New Corporate"}

	mockRepo.EXPECT().CreateCorporate(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, corporate *dao.Corporate) error {
			corporate.ID = expectedCorporate.ID
			return nil
		},
	).Times(1)

	corporate, err := service.CreateCorporate(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, corporate)
	assert.Equal(t, expectedCorporate.Name, corporate.Name)
	assert.Equal(t, expectedCorporate.ID, corporate.ID)
}

func TestCorporateService_GetCorporateByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockCorporateRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewCorporateService(mockRepo, mockHookManager)

	expectedCorporate := &dao.Corporate{ID: 1, Name: "Existing Corporate"}

	mockRepo.EXPECT().GetCorporateByID(gomock.Any(), uint(1)).Return(expectedCorporate, nil).Times(1)

	corporate, err := service.GetCorporateByID(context.Background(), 1)
	assert.NoError(t, err)
	assert.NotNil(t, corporate)
	assert.Equal(t, expectedCorporate.Name, corporate.Name)
}

func TestCorporateService_GetCorporateByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockCorporateRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewCorporateService(mockRepo, mockHookManager)

	mockRepo.EXPECT().GetCorporateByID(gomock.Any(), uint(999)).Return(nil, nil).Times(1)

	corporate, err := service.GetCorporateByID(context.Background(), 999)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "corporate not found")
	assert.Nil(t, corporate)
}

func TestCorporateService_GetAllCorporates(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockCorporateRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewCorporateService(mockRepo, mockHookManager)

	expectedCorporates := []dao.Corporate{
		{ID: 1, Name: "Corporate 1"},
		{ID: 2, Name: "Corporate 2"},
	}

	mockRepo.EXPECT().GetAllCorporates(gomock.Any()).Return(expectedCorporates, nil).Times(1)

	corporates, err := service.GetAllCorporates(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, corporates)
	assert.Len(t, corporates, 2)
	assert.Equal(t, expectedCorporates[0].Name, corporates[0].Name)
}

func TestCorporateService_UpdateCorporate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockCorporateRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewCorporateService(mockRepo, mockHookManager)

	req := &dto.UpdateCorporateRequest{Name: "Updated Corporate"}
	existingCorporate := &dao.Corporate{ID: 1, Name: "Old Corporate"}
	updatedCorporate := &dao.Corporate{ID: 1, Name: "Updated Corporate"}

	mockRepo.EXPECT().GetCorporateByID(gomock.Any(), uint(1)).Return(existingCorporate, nil).Times(1)
	mockRepo.EXPECT().UpdateCorporate(gomock.Any(), gomock.Any()).Return(nil).Times(1)

	corporate, err := service.UpdateCorporate(context.Background(), 1, req)
	assert.NoError(t, err)
	assert.NotNil(t, corporate)
	assert.Equal(t, updatedCorporate.Name, corporate.Name)
}

func TestCorporateService_UpdateCorporate_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockCorporateRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewCorporateService(mockRepo, mockHookManager)

	req := &dto.UpdateCorporateRequest{Name: "Updated Corporate"}

	mockRepo.EXPECT().GetCorporateByID(gomock.Any(), uint(999)).Return(nil, nil).Times(1)

	corporate, err := service.UpdateCorporate(context.Background(), 999, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "corporate not found")
	assert.Nil(t, corporate)
}

func TestCorporateService_DeleteCorporate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockCorporateRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewCorporateService(mockRepo, mockHookManager)

	existingCorporate := &dao.Corporate{ID: 1, Name: "Corporate to Delete"}

	mockRepo.EXPECT().GetCorporateByID(gomock.Any(), uint(1)).Return(existingCorporate, nil).Times(1)
	mockRepo.EXPECT().DeleteCorporate(gomock.Any(), uint(1)).Return(nil).Times(1)

	err := service.DeleteCorporate(context.Background(), 1)
	assert.NoError(t, err)
}

func TestCorporateService_DeleteCorporate_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockCorporateRepositoryInterface(ctrl)
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Changed to mock HookManager

	service := NewCorporateService(mockRepo, mockHookManager)

	mockRepo.EXPECT().GetCorporateByID(gomock.Any(), uint(999)).Return(nil, nil).Times(1)

	err := service.DeleteCorporate(context.Background(), 999)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "corporate not found")
}

func TestCorporateService_CreateCorporate_HookFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_repositories.NewMockCorporateRepositoryInterface(ctrl)
	// Use a mock HookManager to simulate hook failures
	mockHookManager := mock_hooks.NewMockHookManager(ctrl) // Keep mock for HookFailure test

	service := NewCorporateService(mockRepo, mockHookManager)

	req := &dto.CreateCorporateRequest{Name: "Corporate with Hook Failure"}

	// Simulate a pre-create hook failure
	mockHookManager.EXPECT().ExecutePreCreateHooks(gomock.Any(), "corporate_create", gomock.Any()).Return(errors.New("pre-hook failed")).Times(1)

	corporate, err := service.CreateCorporate(context.Background(), req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "pre-hook failed")
	assert.Nil(t, corporate)
}