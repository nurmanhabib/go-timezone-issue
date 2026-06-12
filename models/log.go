package models

import (
	"time"
)

type Log struct {
	ID          uint      `gorm:"primaryKey;autoIncrement"`
	Host        string    `gorm:"type:varchar(255)"`
	Expected    string    `gorm:"type:varchar(255)"`
	Timestamp   time.Time `gorm:"type:timestamp"`
	Timestamptz time.Time `gorm:"type:timestamp"` // Note: MySQL doesn't natively have timestamptz, mapping to timestamp
	CreatedAt   time.Time `gorm:"type:timestamp"`
	UpdatedAt   time.Time `gorm:"type:timestamp"`
	Local       time.Time `gorm:"-"`
}
