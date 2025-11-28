package dao

import "time"

type ImportLog struct {
	ID          uint      `gorm:"primaryKey"`
	FileName    string    `gorm:"column:file_name"`
	Description string    `gorm:"column:description"`
	ImportedAt  time.Time `gorm:"column:imported_at"`
	ImportedBy  string    `gorm:"column:imported_by"`
}

func (ImportLog) TableName() string {
	return "import_logs"
}
