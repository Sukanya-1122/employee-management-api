
package models

import (
	"time"

	"gorm.io/gorm"
)

type Employee struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null"`
	Email       string         `json:"email" gorm:"unique;not null"`
	Department  string         `json:"department"`
	Designation string         `json:"designation"`
	Salary      float64        `json:"salary"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}
