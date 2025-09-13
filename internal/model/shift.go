package model

import "time"

type Shift struct {
	ID        int64     `json:"shift_id"`
	Date      string	`json:"date"`
	TimeStart string    `json:"time_start"`
	TimeEnd   string    `json:"time_end"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ShiftAssignment struct {
	ID      int64 `json:"shift_assignment_id"`
	UserID  int64 `json:"user_id"`
	ShiftID int64 `json:"shift_id"`
}