package repository

import (
	"context"
	"errors"
	"iter"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/project/library/internal/entity"
	"go.uber.org/zap"
)

var _ AuthorRepository = (*postgresRepository)(nil)
var _ BooksRepository = (*postgresRepository)(nil)

type postgresRepository struct {
	db     *pgxpool.Pool
	logger *zap.Logger
}

//goland:noinspection GoExportedFuncWithUnexportedType
func NewPostgresRepository(db *pgxpool.Pool, logger *zap.Logger) *postgresRepository {
	return &postgresRepository{db: db, logger: logger}
}

func (p *postgresRepository) RegisterAuthor(ctx context.Context, author entity.Author) (entity.Author, error) {
	var (
		tx  pgx.Tx
		err error
	)
	if tx, err = extractTx(ctx); err != nil {
		tx, err = p.db.Begin(ctx)

		if err != nil {
			return entity.Author{}, err
		}

		defer func(tx pgx.Tx, ctx context.Context) {
			rollbackErr := tx.Rollback(ctx)
			if rollbackErr != nil && !errors.Is(err, pgx.ErrTxClosed) {
				p.logger.Debug("failed to rollback", zap.Error(rollbackErr))
			}

			_ = tx.Commit(ctx)
		}(tx, ctx)
	}

	const query = `
		INSERT INTO author (name)
		VALUES ($1)
		RETURNING id, name
	`

	var result entity.Author

	err = tx.QueryRow(ctx, query, author.Name).Scan(
		&result.ID,
		&result.Name,
	)

	if err != nil {
		return entity.Author{}, err
	}

	return result, nil
}

func (p *postgresRepository) ChangeAuthorInfo(ctx context.Context, authorID string, updatedAuthor entity.Author) error {
	tx, err := p.db.Begin(ctx)

	if err != nil {
		return err
	}

	defer func(tx pgx.Tx, ctx context.Context) {
		rollbackErr := tx.Rollback(ctx)
		if rollbackErr != nil && !errors.Is(err, pgx.ErrTxClosed) {
			p.logger.Debug("failed to rollback", zap.Error(rollbackErr))
		}
	}(tx, ctx)

	const query = `
        UPDATE author 
        SET name = $1
        WHERE id = $2
`

	ct, err := p.db.Exec(ctx, query, updatedAuthor.Name, authorID)

	if err != nil {
		return err
	}

	if ct.RowsAffected() == 0 {
		return entity.ErrAuthorNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func (p *postgresRepository) GetAuthorInfo(ctx context.Context, authorID string) (entity.Author, error) {
	const query = `
        SELECT id, name
        FROM author
        WHERE id = $1
    `

	var result entity.Author

	err := p.db.QueryRow(ctx, query, authorID).Scan(
		&result.ID,
		&result.Name,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Author{}, entity.ErrAuthorNotFound
	}

	if err != nil {
		return entity.Author{}, err
	}

	return result, nil
}

func rowToBook(row pgx.CollectableRow) (entity.Book, error) {
	book := entity.Book{}
	var authorIDs []*string

	err := row.Scan(
		&book.ID,
		&book.Name,
		&book.CreatedAt,
		&book.UpdatedAt,
		&authorIDs,
	)

	if err != nil {
		return entity.Book{}, err
	}

	if authorIDs == nil || (len(authorIDs) == 1 && authorIDs[0] == nil) {
		book.AuthorIDs = []string{}
	} else {
		book.AuthorIDs = make([]string, len(authorIDs))
		for i, id := range authorIDs {
			book.AuthorIDs[i] = *id
		}
	}

	return book, nil
}

func (p *postgresRepository) GetAuthorBooks(ctx context.Context, authorID string) (
	iter.Seq2[entity.Book, error],
	error,
) {
	const query = `
		SELECT 
			b.id, 
			b.name, 
			b.created_at, 
			b.updated_at,
			(
				SELECT array_agg(author_id) 
				FROM author_book 
				WHERE book_id = b.id
			) AS author_ids
		FROM book b
		WHERE EXISTS (
			SELECT 1 
			FROM author_book ab 
			WHERE ab.book_id = b.id AND ab.author_id = $1
		)
`

	return func(yield func(entity.Book, error) bool) {
		rows, err := p.db.Query(ctx, query, authorID)

		if errors.Is(err, pgx.ErrNoRows) {
			if !yield(entity.Book{}, entity.ErrAuthorNotFound) {
				return
			}
		}
		if err != nil {
			if !yield(entity.Book{}, err) {
				return
			}
		}
		defer rows.Close()

		// TODO: rewrite using batches
		for rows.Next() {
			book, scanErr := rowToBook(rows)
			if scanErr != nil {
				if !yield(entity.Book{}, scanErr) {
					return
				}
			}

			if !yield(book, err) {
				return
			}
		}

		if err := rows.Err(); err != nil {
			if !yield(entity.Book{}, err) {
				return
			}
		}
	}, nil
}

func generateAuthorBookRows(bookID string, book entity.Book) [][]any {
	rows := make([][]interface{}, len(book.AuthorIDs))
	for i, authorID := range book.AuthorIDs {
		rows[i] = []interface{}{authorID, bookID}
	}
	return rows
}

func isNotFoundError(err error) bool {
	var pgErr *pgconn.PgError
	ok := errors.As(err, &pgErr)
	return ok && pgErr.Code == "23503"
}

func (p *postgresRepository) AddBook(ctx context.Context, book entity.Book) (entity.Book, error) {
	var (
		tx  pgx.Tx
		err error
	)
	if tx, err = extractTx(ctx); err != nil {
		tx, err = p.db.Begin(ctx)
		if err != nil {
			return entity.Book{}, err
		}

		defer func(tx pgx.Tx, ctx context.Context) {
			rollbackErr := tx.Rollback(ctx)
			if rollbackErr != nil && !errors.Is(err, pgx.ErrTxClosed) {
				p.logger.Debug("failed to rollback", zap.Error(rollbackErr))
			}
			_ = tx.Commit(ctx)
		}(tx, ctx)
	}

	const insertBookQuery = `
        INSERT INTO book (name)
        VALUES ($1)
        RETURNING id, name, created_at, updated_at
    `

	var result entity.Book

	err = tx.QueryRow(ctx, insertBookQuery,
		book.Name,
	).Scan(
		&result.ID,
		&result.Name,
		&result.CreatedAt,
		&result.UpdatedAt,
	)

	if err != nil {
		return entity.Book{}, err
	}

	_, err = tx.CopyFrom(ctx,
		pgx.Identifier{"author_book"},
		[]string{"author_id", "book_id"},
		pgx.CopyFromRows(generateAuthorBookRows(result.ID, book)),
	)

	if err != nil {
		if isNotFoundError(err) {
			return entity.Book{}, entity.ErrAuthorNotFound
		}
		return entity.Book{}, err
	}

	result.AuthorIDs = book.AuthorIDs
	return result, nil
}

func (p *postgresRepository) UpdateBook(ctx context.Context, bookID string, updatedBook entity.Book) error {
	tx, err := p.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func(tx pgx.Tx, ctx context.Context) {
		rollbackErr := tx.Rollback(ctx)
		if rollbackErr != nil && !errors.Is(err, pgx.ErrTxClosed) {
			p.logger.Debug("failed to rollback", zap.Error(rollbackErr))
		}
	}(tx, ctx)

	const updateBookQuery = `
        UPDATE book 
        SET name = $1
        WHERE id = $2
    `

	result, err := tx.Exec(ctx, updateBookQuery,
		updatedBook.Name,
		bookID,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return entity.ErrBookNotFound
	}

	const deleteAuthorsQuery = `
        DELETE FROM author_book 
        WHERE book_id = $1
    `

	if _, execErr := tx.Exec(ctx, deleteAuthorsQuery, bookID); execErr != nil {
		return execErr
	}

	_, err = tx.CopyFrom(ctx,
		pgx.Identifier{"author_book"},
		[]string{"author_id", "book_id"},
		pgx.CopyFromRows(generateAuthorBookRows(bookID, updatedBook)),
	)

	if err != nil {
		if isNotFoundError(err) {
			return entity.ErrAuthorNotFound
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func (p *postgresRepository) GetBookInfo(ctx context.Context, bookID string) (entity.Book, error) {
	const query = `
        SELECT 
            b.id, 
            b.name, 
            b.created_at, 
            b.updated_at,
            array_agg(a.id) AS author_ids
        FROM book b
        LEFT JOIN author_book ab ON b.id = ab.book_id
        LEFT JOIN author a ON ab.author_id = a.id
        WHERE b.id = $1
        GROUP BY b.id
    `

	var result entity.Book
	var authorIDs []*string

	err := p.db.QueryRow(ctx, query, bookID).Scan(
		&result.ID,
		&result.Name,
		&result.CreatedAt,
		&result.UpdatedAt,
		&authorIDs,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Book{}, entity.ErrBookNotFound
	}

	if err != nil {
		return entity.Book{}, err
	}

	if authorIDs == nil || (len(authorIDs) == 1 && authorIDs[0] == nil) {
		result.AuthorIDs = []string{}
	} else {
		result.AuthorIDs = make([]string, len(authorIDs))
		for i, id := range authorIDs {
			result.AuthorIDs[i] = *id
		}
	}

	return result, nil
}
