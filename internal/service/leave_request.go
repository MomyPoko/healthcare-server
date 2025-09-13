package service

import (
	"errors"
	"healthcare/internal/model"
	"healthcare/internal/repository"
)

type LeaveRequestService interface {
	RequestLeave(input model.LeaveRequest) error
	ListLeaves() ([]model.LeaveRequest, error)
	ApproveLeave(id int64, status string, approverID int64) error
}

type leaveRequestService struct {
	db repository.LeaveRequestRepository
}

func NewLeaveRequestService(db repository.LeaveRequestRepository) LeaveRequestService {
	return &leaveRequestService{db: db}
}

func (s *leaveRequestService) RequestLeave(input model.LeaveRequest) error {
	if input.Reason == "" || input.ShiftAssignmentID == 0 {
		return errors.New("missing required fields")
	}
	input.Status = "pending"
	return s.db.RequestLeave(input)
}

func (s *leaveRequestService) ListLeaves() ([]model.LeaveRequest, error) {
	return s.db.ListLeaves()
}

func (s *leaveRequestService) ApproveLeave(id int64, status string, approverID int64) error {
	if status != "approved" && status != "rejected" {
		return errors.New("invalid status")
	}
	return s.db.ApproveLeave(id, status, approverID)
}