package repositories

import (
    "database/sql"

    "proyecto_go/cmd/models"
)

type SubjectRepository struct {
	DB *sql.DB
}

func NewSubjectRepository(db *sql.DB) SubjectRepository {
	return SubjectRepository{DB: db}
}

func (r SubjectRepository) Create(s models.Subject) error {
	query := `INSERT INTO subjects (name) VALUES (?)`
	_, err := r.DB.Exec(query, s.Name)
	return err
}

func (r SubjectRepository) GetAll() ([]models.Subject, error) {
	query := `SELECT subject_id, name FROM subjects`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subjects []models.Subject
	for rows.Next() {
		var s models.Subject
		rows.Scan(&s.ID, &s.Name)
		subjects = append(subjects, s)
	}
	return subjects, nil
}

func (r SubjectRepository) GetByID(id uint) (models.Subject, error) {
	query := `SELECT subject_id, name FROM subjects WHERE subject_id=?`
	row := r.DB.QueryRow(query, id)

	var s models.Subject
	err := row.Scan(&s.ID, &s.Name)
	return s, err
}

func (r SubjectRepository) Update(s models.Subject) error {
	query := `UPDATE subjects SET name=? WHERE subject_id=?`
	_, err := r.DB.Exec(query, s.Name, s.ID)
	return err
}

func (r SubjectRepository) Delete(id uint) error {
	query := `DELETE FROM subjects WHERE subject_id=?`
	_, err := r.DB.Exec(query, id)
	return err
}
