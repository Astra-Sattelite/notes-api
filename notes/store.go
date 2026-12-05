package notes

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notes-api/dbgen"
)

var ErrNotFound = errors.New("note not found")

type Store struct {
	queries *dbgen.Queries
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{queries: dbgen.New(db)}
}

func toNote(row dbgen.Note) Note {
	return Note{
		ID:        row.ID,
		Title:     row.Title,
		Body:      row.Body,
		CreatedAt: row.CreatedAt,
	}
}

func (st *Store) Create(ctx context.Context, in CreateNoteRequest) (Note, error) {
	row, err := st.queries.CreateNote(ctx, dbgen.CreateNoteParams{
		Title: in.Title,
		Body:  in.Body,
	})
	if err != nil {
		return Note{}, err
	}
	return toNote(row), nil
}

func (st *Store) Get(ctx context.Context, id int64) (Note, error) {
	row, err := st.queries.GetNote(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	if err != nil {
		return Note{}, err
	}
	return toNote(row), nil
}
