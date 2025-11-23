package repositories

import (
	"database/sql"

	"proyecto_ximena/cmd/models"
)

type StudentRepository struct {
	DB *sql.DB
}

func NewStudentRepository(db *sql.DB) StudentRepository {
	return StudentRepository{DB: db}
}

func (r StudentRepository) Create(s models.Student) error {
	query := `INSERT INTO students (name, group_name, email) VALUES (?, ?, ?)`
	_, err := r.DB.Exec(query, s.Name, s.Group, s.Email)
	return err
}

func (r StudentRepository) GetAll() ([]models.Student, error) {
	query := `SELECT student_id, name, group_name, email FROM students`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.Student
	for rows.Next() {
		var s models.Student
		rows.Scan(&s.ID, &s.Name, &s.Group, &s.Email)
		students = append(students, s)
	}
	return students, nil
}

func (r StudentRepository) GetByID(id uint) (models.Student, error) {
	query := `SELECT student_id, name, group_name, email FROM students WHERE student_id=?`
	row := r.DB.QueryRow(query, id)

	var s models.Student
	err := row.Scan(&s.ID, &s.Name, &s.Group, &s.Email)
	return s, err
}

func (r StudentRepository) Update(s models.Student) error {
	query := `UPDATE students SET name=?, group_name=?, email=? WHERE student_id=?`
	_, err := r.DB.Exec(query, s.Name, s.Group, s.Email, s.ID)
	return err
}

func (r StudentRepository) Delete(id uint) error {
	query := `DELETE FROM students WHERE student_id=?`
	_, err := r.DB.Exec(query, id)
	return err
}
