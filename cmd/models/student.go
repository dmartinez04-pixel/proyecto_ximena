package models

type Student struct {
	ID    int    `json:"student_id"`
	Name  string `json:"name"`
	Group string `json:"group"`
	Email string `json:"email"`
}
