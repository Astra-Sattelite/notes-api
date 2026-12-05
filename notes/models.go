package notes

import "time"

type Note struct {
	ID        int64     `json:"id"         example:"1"`
	Title     string    `json:"title"      example:"First note"`
	Body      string    `json:"body"       example:"Hello from Swagger"`
	CreatedAt time.Time `json:"created_at" example:"2026-11-28T12:00:00Z"`
}

type CreateNoteRequest struct {
	Title string `json:"title" example:"First note"`
	Body  string `json:"body"  example:"Hello from Swagger"`
}
