package models

import "time"

type Summary struct {
	ID                 uint      `gorm:"column:summary_id;primaryKey;type:integer;autoIncrement"`
	Title              string    `gorm:"column:title;not null;type:varchar(255);unique"`
	OriginalTranscript string    `gorm:"column:transcript;not null;type:text"`
	CustomInstruction  string    `gorm:"column:instructions;not null;type:text"`
	Brief              string    `gorm:"column:brief;not null;type:text"`
	CreatedAt          time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt          time.Time `gorm:"column:updated_at;autoUpdateTime"`
	UserID             uint      `gorm:"column:user_id;not null"`
}
