package model

import "time"

type LeaveRequest struct {
	ID                int64     `json:"leave_request_id"`
	ShiftAssignmentID int64     `json:"shift_assignment_id"`
	Reason            string    `json:"reason"`
	Status            string    `json:"status"`
	ApprovedBy        *int64     `json:"approved_by"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}