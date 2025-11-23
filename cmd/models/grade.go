package models

type Grade struct {
	Grade_ID   int     `json:"grade_id"`
	Student_ID int     `json:"student_id"`
	Subject_ID int     `json:"subject_id"`
	Grade      float32 `json:"grade"`
}
