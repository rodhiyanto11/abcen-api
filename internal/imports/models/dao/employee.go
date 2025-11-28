package dao

import "time"

type Employee struct {
	ID            uint       `gorm:"primaryKey"`
	EmployeeCode  string     `gorm:"column:employee_code"`
	FullName      string     `gorm:"column:full_name"`
	Email         string     `gorm:"column:email"`
	Phone         string     `gorm:"column:phone"`
	Address       string     `gorm:"column:address"`
	Position      string     `gorm:"column:position"`
	JoinDate      time.Time  `gorm:"column:join_date"`
	CorporateID   uint       `gorm:"column:corporate_id"`
	DepartmentID  *uint      `gorm:"column:department_id"`
	ManagerID     *uint      `gorm:"column:manager_id"`
	ImportLogID   *uint      `gorm:"column:import_log_id"`
	IsActive      bool       `gorm:"column:is_active"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at"`
}

func (Employee) TableName() string {
	return "employees"
}
