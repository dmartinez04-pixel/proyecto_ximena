package repositories

import (
	"database/sql"

	"proyecto_ximena/cmd/models"
)

type GradeRepository struct {
	DB *sql.DB
}

func NewGradeRepository(db *sql.DB) GradeRepository {
	return GradeRepository{DB: db}
}

func (r GradeRepository) Create(g *models.Grade) error {
	result, err := r.DB.Exec(
		`INSERT INTO grades (student_id, subject_id, grade) VALUES (?, ?, ?)`,
		g.Student_ID, g.Subject_ID, g.Grade,
	)
	if err != nil {
		return err
	}

	id, _ := result.LastInsertId()
	g.Grade_ID = int(id)
	return nil
}

func (r GradeRepository) Update(g *models.Grade) error {
	_, err := r.DB.Exec(
		`UPDATE grades SET student_id=?, subject_id=?, grade=? WHERE grade_id=?`,
		g.Student_ID, g.Subject_ID, g.Grade, g.Grade_ID,
	)
	return err
}

func (r GradeRepository) Delete(id uint) error {
	_, err := r.DB.Exec(`DELETE FROM grades WHERE grade_id=?`, id)
	return err
}

func (r GradeRepository) GetByGradeAndStudent(gradeID, studentID uint) (models.Grade, error) {

	row := r.DB.QueryRow(
		`SELECT grade_id, student_id, subject_id, grade 
         FROM grades 
         WHERE grade_id=? AND student_id=?`,
		gradeID, studentID,
	)

	var g models.Grade
	err := row.Scan(&g.Grade_ID, &g.Student_ID, &g.Subject_ID, &g.Grade)
	return g, err
}

func (r GradeRepository) GetByStudent(studentID uint) ([]models.Grade, error) {

	rows, err := r.DB.Query(
		`SELECT grade_id, student_id, subject_id, grade 
         FROM grades WHERE student_id=?`,
		studentID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Grade

	for rows.Next() {
		var g models.Grade
		rows.Scan(&g.Grade_ID, &g.Student_ID, &g.Subject_ID, &g.Grade)
		list = append(list, g)
	}

	return list, nil
}
