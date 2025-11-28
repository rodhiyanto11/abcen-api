package services

import (
	"mime/multipart"
)

type ImportLogServiceInterface interface {
	ImportEmployeesFromExcel(file *multipart.FileHeader, importedBy string) error
}
