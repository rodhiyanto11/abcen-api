package dto

import "time"

type ImportLogResponse struct {
	ID          uint      `json:"id"`
	FileName    string    `json:"file_name"`
	Description string    `json:"description"`
	ImportedAt  time.Time `json:"imported_at"`
	ImportedBy  string    `json:"imported_by"`
}

type EmployeeFromExcel struct {
	EmployeeCode string `json:"employee_code"`
	FullName     string `json:"full_name"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	Address      string `json:"address"`
	Position     string `json:"position"`
	JoinDate     string `json:"join_date"`
	CorporateID  uint   `json:"corporate_id"`
	DepartmentID *uint  `json:"department_id"`
	ManagerID    *uint  `json:"manager_id"`
	IsActive     bool   `json:"is_active"`
}
