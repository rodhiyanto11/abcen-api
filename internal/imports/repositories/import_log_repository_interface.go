package repositories

import (
	"abcen-api/internal/imports/models/dao"
)

type ImportLogRepositoryInterface interface {
	Create(importLog *dao.ImportLog) error
	CreateEmployees(employees []*dao.Employee) error
}
