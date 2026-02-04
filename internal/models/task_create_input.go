package models

type CreateTaskInput struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}
