package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"proyecto_ximena/cmd/handlers"
	"proyecto_ximena/cmd/repositories"
	"proyecto_ximena/cmd/routes"

	_ "modernc.org/sqlite"
)

func main() {

	db, err := sql.Open("sqlite", "./sistema.db")
	if err != nil {
		log.Fatal("Error abriendo la base: ", err)
	}

	db.Exec("PRAGMA foreign_keys = ON;")

	createTables(db)

	studentRepo := repositories.NewStudentRepository(db)
	subjectRepo := repositories.NewSubjectRepository(db)
	gradeRepo := repositories.NewGradeRepository(db)

	studentHandler := handlers.NewStudentHandler(studentRepo)
	subjectHandler := handlers.NewSubjectHandler(subjectRepo)
	gradeHandler := handlers.NewGradeHandler(gradeRepo)

	routes.SetupRoutes(studentHandler, subjectHandler, gradeHandler)

	fmt.Println("Servidor iniciado en http://localhost:5050")
	http.ListenAndServe(":5050", nil)
}

func createTables(db *sql.DB) {
	studentTable := `
	CREATE TABLE IF NOT EXISTS students (
		student_id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT,
		group_name TEXT,
		email TEXT
	);`

	subjectTable := `
	CREATE TABLE IF NOT EXISTS subjects (
		subject_id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT
	);`

	gradeTable := `
	CREATE TABLE IF NOT EXISTS grades (
    grade_id INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id INTEGER NOT NULL,
    subject_id INTEGER NOT NULL,
    grade REAL NOT NULL,
    FOREIGN KEY(student_id) REFERENCES students(student_id) ON DELETE CASCADE,
    FOREIGN KEY(subject_id) REFERENCES subjects(subject_id) ON DELETE CASCADE
);`
	db.Exec(studentTable)
	db.Exec(subjectTable)
	db.Exec(gradeTable)
}
