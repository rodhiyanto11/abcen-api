package repositories

import (
	"context"

	"abcen-api/internal/corporates/models/dao"
)

type CorporateRepositoryInterface interface {
	CreateCorporate(ctx context.Context, corporate *dao.Corporate) error
	GetCorporateByID(ctx context.Context, id uint) (*dao.Corporate, error)
	GetAllCorporates(ctx context.Context) ([]dao.Corporate, error)
	UpdateCorporate(ctx context.Context, corporate *dao.Corporate) error
	DeleteCorporate(ctx context.Context, id uint) error
}
