package dto

type CreateDepartmentRequest struct {
	CorporateID uint   `json:"corporate_id" validate:"required"`
	Name        string `json:"name" validate:"required"`
}

type UpdateDepartmentRequest struct {
	CorporateID uint   `json:"corporate_id" validate:"required"`
	Name        string `json:"name" validate:"required"`
}

type DepartmentResponse struct {
	ID          uint   `json:"id"`
	CorporateID uint   `json:"corporate_id"`
	Name        string `json:"name"`
}
