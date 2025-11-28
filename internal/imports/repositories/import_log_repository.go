package repositories

import (
	"abcen-api/database"
	"abcen-api/internal/imports/models/dao"
)

type ImportLogRepository struct {
	db *database.DBWrapper
}

func NewImportLogRepository(db *database.DBWrapper) *ImportLogRepository {
	return &ImportLogRepository{db: db}
}

func (r *ImportLogRepository) Create(importLog *dao.ImportLog) error {
	return r.db.DB.Create(importLog).Error
}

func (r *ImportLogRepository) CreateEmployees(employees []*dao.Employee) error {
	return r.db.DB.CreateInBatches(employees, 100).Error
}
