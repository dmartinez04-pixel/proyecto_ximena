package routes

import (
	"net/http"

	"proyecto_ximena/cmd/handlers"
)

func SetupRoutes(
	studentHandler *handlers.StudentHandler,
	subjectHandler *handlers.SubjectHandler,
	gradeHandler *handlers.GradeHandler,
) {

	http.HandleFunc("/students", studentHandler.HandleStudents)
	http.HandleFunc("/students/", studentHandler.HandleStudentByID)

	http.HandleFunc("/subjects", subjectHandler.HandleSubjects)
	http.HandleFunc("/subjects/", subjectHandler.HandleSubjectByID)

	http.HandleFunc("/grades", gradeHandler.HandleGrades)

	http.HandleFunc("/grades/student/", gradeHandler.HandleGradesByStudent)

	http.HandleFunc("/grades/", gradeHandler.HandleGradeByID)
}
