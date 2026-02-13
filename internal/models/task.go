package models

type Task struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	Priority string `json:"priority"`
	Status   string `json:"status"`
	Author   string `json:"author"`
}
