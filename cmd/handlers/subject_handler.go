package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"proyecto_ximena/cmd/models"
	"proyecto_ximena/cmd/repositories"
)

type SubjectHandler struct {
	Repo repositories.SubjectRepository
}

func NewSubjectHandler(repo repositories.SubjectRepository) *SubjectHandler {
	return &SubjectHandler{Repo: repo}
}

func (h *SubjectHandler) HandleSubjects(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		list, _ := h.Repo.GetAll()
		json.NewEncoder(w).Encode(list)
		return
	}

	if r.Method == http.MethodPost {
		var s models.Subject
		json.NewDecoder(r.Body).Decode(&s)
		h.Repo.Create(s)
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(s)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *SubjectHandler) HandleSubjectByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/subjects/")
	id, _ := strconv.Atoi(idStr)

	if r.Method == http.MethodGet {
		s, err := h.Repo.GetByID(uint(id))
		if err != nil {
			http.Error(w, "No encontrado", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(s)
		return
	}

	if r.Method == http.MethodPut {
		var s models.Subject
		json.NewDecoder(r.Body).Decode(&s)
		s.ID = int(id)
		h.Repo.Update(s)
		json.NewEncoder(w).Encode(s)
		return
	}

	if r.Method == http.MethodDelete {
		h.Repo.Delete(uint(id))
		w.Write([]byte(`{"mensaje":"eliminado"}`))
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
