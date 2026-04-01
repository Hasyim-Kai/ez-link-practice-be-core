package domain

import (
	"time"
)

type Holiday struct {
	Name string    `json:"name" gorm:"not null;size:200"`
	Type string    `json:"type" gorm:"type:varchar(50);not null"`
	Date time.Time `json:"date" gorm:"not null;uniqueIndex:idx_holiday_date"`
	BaseModel
}

func (Holiday) TableName() string {
	return "holidays"
}
