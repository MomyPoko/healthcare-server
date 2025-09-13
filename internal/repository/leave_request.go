package repository

import (
	"database/sql"
	"healthcare/internal/model"
)

type LeaveRequestRepository interface {
	RequestLeave(input model.LeaveRequest) error
	ListLeaves() ([]model.LeaveRequest, error)
	ApproveLeave(id int64, status string, approverID int64) error
}

type leaveRequestRepository struct {
	db *sql.DB
}

func NewLeaveRequestRepository(db *sql.DB) LeaveRequestRepository {
	return &leaveRequestRepository{db: db}
}

func (r *leaveRequestRepository) RequestLeave(input model.LeaveRequest) error {
	query := `INSERT INTO leave_requests (shift_assignment_id, reason, status, approved_by)
	          VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, input.ShiftAssignmentID, input.Reason, input.Status, nil) // 👈 ส่ง NULL ไป
	return err
}

func (r *leaveRequestRepository) ListLeaves() ([]model.LeaveRequest, error) {
	query := `SELECT * FROM leave_requests`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var leaves []model.LeaveRequest
	for rows.Next() {
		var req model.LeaveRequest
		err := rows.Scan(&req.ID, &req.ShiftAssignmentID, &req.Reason, &req.Status, &req.ApprovedBy, &req.CreatedAt, &req.UpdatedAt)
		if err != nil {
			return nil, err
		}
		leaves = append(leaves, req)
	}
	return leaves, nil
}

func (r *leaveRequestRepository) ApproveLeave(id int64, status string, approverID int64) error {
	query := `
		UPDATE leave_requests 
		SET status = $1, approved_by = $2, updated_at = NOW()
		WHERE leave_request_id = $3
	`
	_, err := r.db.Exec(query, status, approverID, id)
	return err
}