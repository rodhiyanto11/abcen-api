package services

import (
	"context"

	"abcen-api/internal/corporates/models/dao"
	"abcen-api/internal/corporates/models/dto"
)

type CorporateServiceInterface interface {
	CreateCorporate(ctx context.Context, req *dto.CreateCorporateRequest) (*dao.Corporate, error)
	GetCorporateByID(ctx context.Context, id uint) (*dao.Corporate, error)
	GetAllCorporates(ctx context.Context) ([]dao.Corporate, error)
	UpdateCorporate(ctx context.Context, id uint, req *dto.UpdateCorporateRequest) (*dao.Corporate, error)
	DeleteCorporate(ctx context.Context, id uint) error
}
