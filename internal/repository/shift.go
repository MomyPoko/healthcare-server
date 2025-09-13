package repository

import (
	"database/sql"
	"healthcare/internal/model"
)

type ShiftRepository interface {
	CreateShift(input model.Shift) error
	AssignShift(input model.ShiftAssignment) error
	GetShiftsByName(name string) ([]model.Shift, error)
	GetAllShifts() ([]model.Shift, error)
}

type shiftRepository struct {
	db *sql.DB
}

func NewShiftRepository(db *sql.DB) ShiftRepository {
	return &shiftRepository{db: db}
}

func (r *shiftRepository) CreateShift(input model.Shift) error {
	query := `INSERT INTO shifts (date, start_time, end_time) 
	          VALUES ($1, $2, $3)`

	_, err := r.db.Exec(query, input.Date, input.TimeStart, input.TimeEnd)
	return err
}

func (r *shiftRepository) AssignShift(input model.ShiftAssignment) error {
	query := `INSERT INTO shift_assignments (user_id, shift_id) VALUES ($1, $2)`

	_, err := r.db.Exec(query, input.UserID, input.ShiftID)
	return err
}

func (r *shiftRepository) GetShiftsByName(name string) ([]model.Shift, error) {
	query := `
		SELECT s.shift_id, s.date, s.start_time, s.end_time, s.created_at, s.updated_at
		FROM shifts s
		JOIN shift_assignments sa ON s.shift_id = sa.shift_id
		JOIN users u ON sa.user_id = u.user_id
		WHERE u.name = $1
		ORDER BY s.date ASC
	`

	rows, err := r.db.Query(query, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shifts []model.Shift
	for rows.Next() {
		var s model.Shift
		err := rows.Scan(&s.ID, &s.Date, &s.TimeStart, &s.TimeEnd, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return nil, err
		}
		shifts = append(shifts, s)
	}

	return shifts, nil
}

func (r *shiftRepository) GetAllShifts() ([]model.Shift, error) {
	rows, err := r.db.Query("SELECT * FROM shifts ORDER BY date")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shifts []model.Shift
	for rows.Next() {
		var s model.Shift
		if err := rows.Scan(&s.ID, &s.Date, &s.TimeStart, &s.TimeEnd, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		shifts = append(shifts, s)
	}
	return shifts, nil
}