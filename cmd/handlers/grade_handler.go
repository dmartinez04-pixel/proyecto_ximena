package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"proyecto_ximena/cmd/models"
	"proyecto_ximena/cmd/repositories"
)

type GradeHandler struct {
	Repo repositories.GradeRepository
}

func NewGradeHandler(repo repositories.GradeRepository) *GradeHandler {
	return &GradeHandler{Repo: repo}
}

func (h *GradeHandler) HandleGrades(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodPost {
		var g models.Grade
		json.NewDecoder(r.Body).Decode(&g)

		err := h.Repo.Create(&g)
		if err != nil {
			http.Error(w, "Error al crear calificación", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintf(w, "Grade Created:\nID: %d\nStudent: %d\nSubject: %d\nGrade: %.2f",
			g.Grade_ID, g.Student_ID, g.Subject_ID, g.Grade)
		return
	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

func (h *GradeHandler) HandleGradeByID(w http.ResponseWriter, r *http.Request) {

	path := strings.TrimPrefix(r.URL.Path, "/grades/")
	parts := strings.Split(path, "/")

	if len(parts) == 3 && parts[1] == "student" {

		gradeID, _ := strconv.Atoi(parts[0])
		studentID, _ := strconv.Atoi(parts[2])

		g, err := h.Repo.GetByGradeAndStudent(uint(gradeID), uint(studentID))
		if err != nil {
			http.Error(w, "No se encontró la calificación para ese estudiante", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintf(w, "Grade Info:\nID: %d\nStudent: %d\nSubject: %d\nGrade: %.2f",
			g.Grade_ID, g.Student_ID, g.Subject_ID, g.Grade)
		return
	}

	if len(parts) == 1 {

		gradeID, _ := strconv.Atoi(parts[0])

		if r.Method == http.MethodPut {

			var g models.Grade
			json.NewDecoder(r.Body).Decode(&g)

			g.Grade_ID = int(gradeID)
			err := h.Repo.Update(&g)

			if err == sql.ErrNoRows {
				http.Error(w, "Calificación no encontrada", http.StatusNotFound)
				return
			}

			if err != nil {
				http.Error(w, "Error actualizando la calificación", http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprintf(w, "Grade updated:\nID: %d\nStudent: %d\nSubject: %d\nGrade: %.2f",
				g.Grade_ID, g.Student_ID, g.Subject_ID, g.Grade)
			return
		}

		if r.Method == http.MethodDelete {
			err := h.Repo.Delete(uint(gradeID))
			if err != nil {
				http.Error(w, "Error al eliminar la calificación", http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprintf(w, "Grade %d deleted", gradeID)
			return
		}
	}

	http.Error(w, "Invalid route", http.StatusBadRequest)
}

func (h *GradeHandler) HandleGradesByStudent(w http.ResponseWriter, r *http.Request) {

	idStr := strings.TrimPrefix(r.URL.Path, "/grades/student/")
	id, _ := strconv.Atoi(idStr)

	grades, err := h.Repo.GetByStudent(uint(id))
	if err != nil {
		http.Error(w, "Estudiante no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(grades)
}
