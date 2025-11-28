package services

import (
	"abcen-api/internal/imports/models/dao"
	"abcen-api/internal/imports/repositories"
	"fmt"
	"github.com/xuri/excelize/v2"
	"mime/multipart"
	"strconv"
	"time"
)

type ImportLogService struct {
	repo repositories.ImportLogRepositoryInterface
}

func NewImportLogService(repo repositories.ImportLogRepositoryInterface) *ImportLogService {
	return &ImportLogService{repo: repo}
}

func (s *ImportLogService) ImportEmployeesFromExcel(file *multipart.FileHeader, importedBy string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	f, err := excelize.OpenReader(src)
	if err != nil {
		return err
	}

	rows, err := f.GetRows("Sheet1")
	if err != nil {
		return err
	}

	importLog := &dao.ImportLog{
		FileName:    file.Filename,
		Description: fmt.Sprintf("Importing %d employees", len(rows)-1),
		ImportedAt:  time.Now(),
		ImportedBy:  importedBy,
	}

	if err := s.repo.Create(importLog); err != nil {
		return err
	}

	var employees []*dao.Employee
	for i, row := range rows {
		if i == 0 { // skip header
			continue
		}

		joinDate, _ := time.Parse("2006-01-02", row[6])
		corporateID, _ := strconv.ParseUint(row[7], 10, 32)

		var departmentID *uint
		if row[8] != "" {
			val, _ := strconv.ParseUint(row[8], 10, 32)
			v := uint(val)
			departmentID = &v
		}

		var managerID *uint
		if row[9] != "" {
			val, _ := strconv.ParseUint(row[9], 10, 32)
			v := uint(val)
			managerID = &v
		}

		isActive, _ := strconv.ParseBool(row[10])

		employee := &dao.Employee{
			EmployeeCode: row[0],
			FullName:     row[1],
			Email:        row[2],
			Phone:        row[3],
			Address:      row[4],
			Position:     row[5],
			JoinDate:     joinDate,
			CorporateID:  uint(corporateID),
			DepartmentID: departmentID,
			ManagerID:    managerID,
			ImportLogID:  &importLog.ID,
			IsActive:     isActive,
		}
		employees = append(employees, employee)
	}

	return s.repo.CreateEmployees(employees)
}
