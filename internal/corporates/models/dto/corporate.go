package dto

type CreateCorporateRequest struct {
	Name string `json:"name" validate:"required"`
}

type UpdateCorporateRequest struct {
	Name string `json:"name" validate:"required"`
}

type CorporateResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
