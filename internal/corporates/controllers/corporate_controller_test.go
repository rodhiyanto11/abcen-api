package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	mock_services "abcen-api/internal/corporates/controllers/mocks"
	"abcen-api/internal/corporates/models/dao"
	"abcen-api/internal/corporates/models/dto"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func setupCorporateControllerTest(t *testing.T) (*CorporateController, *mock_services.MockCorporateServiceInterface, *gin.Engine) {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	mockService := mock_services.NewMockCorporateServiceInterface(ctrl)
	logger, _ := zap.NewDevelopment() // Use a development logger for tests

	controller := NewCorporateController(mockService, logger)

	r := gin.Default()
	return controller, mockService, r
}

func TestCorporateController_CreateCorporate(t *testing.T) {
	controller, mockService, r := setupCorporateControllerTest(t)
	r.POST("/corporates", controller.CreateCorporate)

	reqBody := dto.CreateCorporateRequest{Name: "Test Corporate"}
	jsonBody, _ := json.Marshal(reqBody)

	expectedCorporate := &dao.Corporate{ID: 1, Name: "Test Corporate"}

	mockService.EXPECT().CreateCorporate(gomock.Any(), gomock.Any()).Return(expectedCorporate, nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/corporates", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
	assert.Equal(t, float64(1), response["data"].(map[string]interface{})["id"])
}

func TestCorporateController_CreateCorporate_InvalidInput(t *testing.T) {
	controller, _, r := setupCorporateControllerTest(t)
	r.POST("/corporates", controller.CreateCorporate)

	reqBody := dto.CreateCorporateRequest{Name: ""} // Invalid name
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/corporates", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, false, response["status"])
	assert.Contains(t, response["message"], "Name' failed on the 'required' tag")
}

func TestCorporateController_GetCorporateByID(t *testing.T) {
	controller, mockService, r := setupCorporateControllerTest(t)
	r.GET("/corporates/:id", controller.GetCorporateByID)

	expectedCorporate := &dao.Corporate{ID: 1, Name: "Existing Corporate"}

	mockService.EXPECT().GetCorporateByID(gomock.Any(), uint(1)).Return(expectedCorporate, nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/corporates/1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
	assert.Equal(t, float64(1), response["data"].(map[string]interface{})["id"])
}

func TestCorporateController_GetCorporateByID_NotFound(t *testing.T) {
	controller, mockService, r := setupCorporateControllerTest(t)
	r.GET("/corporates/:id", controller.GetCorporateByID)

	mockService.EXPECT().GetCorporateByID(gomock.Any(), uint(999)).Return(nil, errors.New("corporate not found")).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/corporates/999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, false, response["status"])
	assert.Contains(t, response["message"], "corporate not found")
}

func TestCorporateController_GetAllCorporates(t *testing.T) {
	controller, mockService, r := setupCorporateControllerTest(t)
	r.GET("/corporates", controller.GetAllCorporates)

	expectedCorporates := []dao.Corporate{
		{ID: 1, Name: "Corporate 1"},
		{ID: 2, Name: "Corporate 2"},
	}

	mockService.EXPECT().GetAllCorporates(gomock.Any()).Return(expectedCorporates, nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/corporates", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
	assert.Len(t, response["data"], 2)
}

func TestCorporateController_UpdateCorporate(t *testing.T) {
	controller, mockService, r := setupCorporateControllerTest(t)
	r.PUT("/corporates/:id", controller.UpdateCorporate)

	reqBody := dto.UpdateCorporateRequest{Name: "Updated Corporate"}
	jsonBody, _ := json.Marshal(reqBody)

	updatedCorporate := &dao.Corporate{ID: 1, Name: "Updated Corporate"}

	mockService.EXPECT().UpdateCorporate(gomock.Any(), uint(1), gomock.Any()).Return(updatedCorporate, nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/corporates/1", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
	assert.Equal(t, float64(1), response["data"].(map[string]interface{})["id"])
	assert.Equal(t, "Updated Corporate", response["data"].(map[string]interface{})["name"])
}

func TestCorporateController_DeleteCorporate(t *testing.T) {
	controller, mockService, r := setupCorporateControllerTest(t)
	r.DELETE("/corporates/:id", controller.DeleteCorporate)

	mockService.EXPECT().DeleteCorporate(gomock.Any(), uint(1)).Return(nil).Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/corporates/1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, true, response["status"])
}
