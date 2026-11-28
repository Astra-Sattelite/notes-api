package notes

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("note not found")

type Store struct {
	db *pgxpool.Pool
}

func (st *Store) Create(ctx context.Context, in CreateNoteRequest) (Note, error) {
	var note Note
	err := st.db.QueryRow(ctx,
		`
            INSERT INTO notes (title, body)
            VALUES ($1, $2)
            RETURNING id, title, body, created_at
        `,
		in.Title, in.Body,
	).Scan(&note.ID, &note.Title, &note.Body, &note.CreatedAt)
	return note, err
}

func (st *Store) Get(ctx context.Context, id int64) (Note, error) {
	var note Note
	err := st.db.QueryRow(ctx,
		`
            SELECT id, title, body, created_at
            FROM notes
            WHERE id = $1
        `,
		id,
	).Scan(&note.ID, &note.Title, &note.Body, &note.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	return note, err
}
