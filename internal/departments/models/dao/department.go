package dao

import (
	"time"

	corporate_dao "abcen-api/internal/corporates/models/dao"
	"gorm.io/gorm"
)

type Department struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CorporateID uint           `gorm:"not null" json:"corporate_id"`
	Name        string         `gorm:"type:varchar(255);not null" json:"name"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	Corporate corporate_dao.Corporate `gorm:"foreignKey:CorporateID" json:"corporate"`
}