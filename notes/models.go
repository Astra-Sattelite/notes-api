package notes

import "time"

type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateNoteRequest struct {
	Title string `json:"title" example:"First note"`
	Body  string `json:"body"  example:"Hello from Swagger"`
}
