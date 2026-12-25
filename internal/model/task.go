package model

type Task struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type Changes struct {
	Title     *string `json:"title"`
	Completed *bool   `json:"completed"`
}
