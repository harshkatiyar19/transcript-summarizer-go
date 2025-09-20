package dto

import "time"

type SummaryListDto struct {
	ID        uint      `json:"id" gorm:"column:summary_id"`
	Title     string    `json:"title" gorm:"column:title"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at"`
}

type SummaryRequestDto struct {
	Title              string `json:"title" binding:"required"`
	OriginalTranscript string `json:"transcript" binding:"required"`
	CustomInstruction  string `json:"instructions" binding:"required"`
}

type SummaryResponseDto struct {
	Title              string `json:"title" gorm:"column:title"`
	OriginalTranscript string `json:"transcript" gorm:"column:transcript"`
	Brief              string `json:"brief" gorm:"column:brief"`
}
