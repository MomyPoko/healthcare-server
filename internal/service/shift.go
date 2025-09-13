package service

import (
	"healthcare/internal/model"
	"healthcare/internal/repository"
)

type ShiftService interface {
	CreateShift(shift model.Shift) error
	AssignShift(assignment model.ShiftAssignment) error
	GetMySchedule(name string) ([]model.Shift, error)
	GetAllShifts() ([]model.Shift, error)
}

type shiftService struct {
	db repository.ShiftRepository
}

func NewShiftService(db repository.ShiftRepository) ShiftService {
	return &shiftService{db: db}
}

func (s *shiftService) CreateShift(shift model.Shift) error {
	return s.db.CreateShift(shift)
}

func (s *shiftService) AssignShift(assignment model.ShiftAssignment) error {
	return s.db.AssignShift(assignment)
}

func (s *shiftService) GetMySchedule(name string) ([]model.Shift, error) {
	return s.db.GetShiftsByName(name)
}

func (s *shiftService) GetAllShifts() ([]model.Shift, error) {
	return s.db.GetAllShifts()
}