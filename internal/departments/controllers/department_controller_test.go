package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	mock_services "abcen-api/internal/departments/controllers/mocks"
	"abcen-api/internal/departments/models/dao"
	"abcen-api/internal/departments/models/dto"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func setupDepartmentControllerTest(t *testing.T) (*DepartmentController, *mock_services.MockDepartmentServiceInterface, *gin.Engine) {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	mockService := mock_services.NewMockDepartmentServiceInterface(ctrl)
	logger, _ := zap.NewDevelopment() // Use a development logger for tests

	controller := NewDepartmentController(mockService, logger)

	r := gin.Default()
	return controller, mockService, r
}

func TestDepartmentController_CreateDepartment(t *testing.T) {
	controller, mockService, r := setupDepartmentControllerTest(t)
	r.POST("/departments", controller.CreateDepartment)

	reqBody := dto.CreateDepartmentRequest{CorporateID: 1, Name: "Test Department"}
	jsonBody, _ := json.Marshal(reqBody)

	expectedDepartment := &dao.Department{ID: 1, CorporateID: 1, Name: "Test Department"}

	mockService.EXPECT().CreateDepartment(gomock.Any(), gomock.Any()).Return(expectedDepartment, nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/departments", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
	assert.Equal(t, float64(1), response["data"].(map[string]interface{})["id"])
}

func TestDepartmentController_CreateDepartment_InvalidInput(t *testing.T) {
	controller, _, r := setupDepartmentControllerTest(t)
	r.POST("/departments", controller.CreateDepartment)

	reqBody := dto.CreateDepartmentRequest{CorporateID: 0, Name: ""} // Invalid input
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/departments", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, false, response["status"])
	assert.Contains(t, response["message"], "CorporateID' failed on the 'required' tag")
}

func TestDepartmentController_GetDepartmentByID(t *testing.T) {
	controller, mockService, r := setupDepartmentControllerTest(t)
	r.GET("/departments/:id", controller.GetDepartmentByID)

	expectedDepartment := &dao.Department{ID: 1, CorporateID: 1, Name: "Existing Department"}

	mockService.EXPECT().GetDepartmentByID(gomock.Any(), uint(1)).Return(expectedDepartment, nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/departments/1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
	assert.Equal(t, float64(1), response["data"].(map[string]interface{})["id"])
}

func TestDepartmentController_GetDepartmentByID_NotFound(t *testing.T) {
	controller, mockService, r := setupDepartmentControllerTest(t)
	r.GET("/departments/:id", controller.GetDepartmentByID)

	mockService.EXPECT().GetDepartmentByID(gomock.Any(), uint(999)).Return(nil, errors.New("department not found")).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/departments/999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, false, response["status"])
	assert.Contains(t, response["message"], "department not found")
}

func TestDepartmentController_GetAllDepartments(t *testing.T) {
	controller, mockService, r := setupDepartmentControllerTest(t)
	r.GET("/departments", controller.GetAllDepartments)

	expectedDepartments := []dao.Department{
		{ID: 1, CorporateID: 1, Name: "Department 1"},
		{ID: 2, CorporateID: 1, Name: "Department 2"},
	}

	mockService.EXPECT().GetAllDepartments(gomock.Any()).Return(expectedDepartments, nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/departments", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
	assert.Len(t, response["data"], 2)
}

func TestDepartmentController_UpdateDepartment(t *testing.T) {
	controller, mockService, r := setupDepartmentControllerTest(t)
	r.PUT("/departments/:id", controller.UpdateDepartment)

	reqBody := dto.UpdateDepartmentRequest{CorporateID: 1, Name: "Updated Department"}
	jsonBody, _ := json.Marshal(reqBody)

	updatedDepartment := &dao.Department{ID: 1, CorporateID: 1, Name: "Updated Department"}

	mockService.EXPECT().UpdateDepartment(gomock.Any(), uint(1), gomock.Any()).Return(updatedDepartment, nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/departments/1", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
	assert.Equal(t, float64(1), response["data"].(map[string]interface{})["id"])
	assert.Equal(t, "Updated Department", response["data"].(map[string]interface{})["name"])
}

func TestDepartmentController_DeleteDepartment(t *testing.T) {
	controller, mockService, r := setupDepartmentControllerTest(t)
	r.DELETE("/departments/:id", controller.DeleteDepartment)

	mockService.EXPECT().DeleteDepartment(gomock.Any(), uint(1)).Return(nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/departments/1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
}

func TestDepartmentController_GetDepartmentsByCorporateID(t *testing.T) {
	controller, mockService, r := setupDepartmentControllerTest(t)
	r.GET("/departments/corporate/:corporateID", controller.GetDepartmentsByCorporateID)

	expectedDepartments := []dao.Department{
		{ID: 1, CorporateID: 1, Name: "Department 1"},
		{ID: 2, CorporateID: 1, Name: "Department 2"},
	}

	mockService.EXPECT().GetDepartmentsByCorporateID(gomock.Any(), uint(1)).Return(expectedDepartments, nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/departments/corporate/1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
	assert.Len(t, response["data"], 2)
}
