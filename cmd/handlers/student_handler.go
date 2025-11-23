package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"proyecto_go/cmd/models"
	"proyecto_go/cmd/repositories"
)

type StudentHandler struct {
	Repo repositories.StudentRepository
}

func NewStudentHandler(repo repositories.StudentRepository) *StudentHandler {
	return &StudentHandler{Repo: repo}
}

func (h *StudentHandler) HandleStudents(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		list, _ := h.Repo.GetAll()
		json.NewEncoder(w).Encode(list)
		return
	}

	if r.Method == http.MethodPost {
		var s models.Student
		json.NewDecoder(r.Body).Decode(&s)
		h.Repo.Create(s)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(s)
		return
	}

	http.Error(w, "Method not allowed", 405)
}

func (h *StudentHandler) HandleStudentByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/students/")
	id, _ := strconv.Atoi(idStr)

	if r.Method == http.MethodGet {
		s, err := h.Repo.GetByID(uint(id))
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(s)
		return
	}

	if r.Method == http.MethodPut {
		var s models.Student
		json.NewDecoder(r.Body).Decode(&s)
		s.ID = int(id)
		h.Repo.Update(s)
		json.NewEncoder(w).Encode(s)
		return
	}

	if r.Method == http.MethodDelete {
		h.Repo.Delete(uint(id))
		w.Write([]byte(`{"Student deleted"}`))
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
