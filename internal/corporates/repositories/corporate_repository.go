package repositories

import (
	"context"
	"errors"

	"abcen-api/database"
	"abcen-api/internal/corporates/models/dao"

	"gorm.io/gorm"
)

type CorporateRepository struct {
	db *database.DBWrapper
}

func NewCorporateRepository(db *database.DBWrapper) *CorporateRepository {
	return &CorporateRepository{db: db}
}

func (r *CorporateRepository) CreateCorporate(ctx context.Context, corporate *dao.Corporate) error {
	return r.db.DB.WithContext(ctx).Create(corporate).Error
}

func (r *CorporateRepository) GetCorporateByID(ctx context.Context, id uint) (*dao.Corporate, error) {
	var corporate dao.Corporate
	err := r.db.DB.WithContext(ctx).First(&corporate, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Or a custom error indicating not found
		}
		return nil, err
	}
	return &corporate, nil
}

func (r *CorporateRepository) GetAllCorporates(ctx context.Context) ([]dao.Corporate, error) {
	var corporates []dao.Corporate
	err := r.db.DB.WithContext(ctx).Find(&corporates).Error
	if err != nil {
		return nil, err
	}
	return corporates, nil
}

func (r *CorporateRepository) UpdateCorporate(ctx context.Context, corporate *dao.Corporate) error {
	return r.db.DB.WithContext(ctx).Save(corporate).Error
}

func (r *CorporateRepository) DeleteCorporate(ctx context.Context, id uint) error {
	return r.db.DB.WithContext(ctx).Delete(&dao.Corporate{}, id).Error
}
