package models

type Task struct {
	ID          string `json:"id"`
	Title       string `json:"tittle"`
	Description string `json:"description"`
	Status      string `json:"status"`
}
