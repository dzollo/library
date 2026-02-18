//go:generate go run go.uber.org/mock/mockgen@latest -typed -package=repository_mock -source=interfaces.go -destination=../../../mocks/repository_mock/repository_mock.go
package repository

import (
	"context"
	"iter"
	"time"

	"github.com/project/library/internal/entity"
)

type (
	AuthorRepository interface {
		RegisterAuthor(ctx context.Context, author entity.Author) (entity.Author, error)
		ChangeAuthorInfo(ctx context.Context, authorID string, updatedAuthor entity.Author) error
		GetAuthorInfo(ctx context.Context, authorID string) (entity.Author, error)
		GetAuthorBooks(ctx context.Context, authorID string) (iter.Seq2[entity.Book, error], error)
	}

	BooksRepository interface {
		AddBook(ctx context.Context, book entity.Book) (entity.Book, error)
		UpdateBook(ctx context.Context, bookID string, updatedBook entity.Book) error
		GetBookInfo(ctx context.Context, bookID string) (entity.Book, error)
	}

	OutboxRepository interface {
		SendMessage(ctx context.Context, idempotencyKey string, kind OutboxKind, message []byte) error
		GetMessages(ctx context.Context, batchSize int, inProgressTTL time.Duration) ([]OutboxData, error)
		MarkAsProcessed(ctx context.Context, idempotencyKeys []string) error
	}

	OutboxData struct {
		IdempotencyKey string
		Kind           OutboxKind
		RawData        []byte
	}
)

type OutboxKind int

const (
	OutboxKindUndefined OutboxKind = iota
	OutboxKindBook
	OutboxKindAuthor
)

func (o OutboxKind) String() string {
	switch o {
	case OutboxKindBook:
		return "book"
	case OutboxKindAuthor:
		return "author"
	default:
		return "undefined"
	}
}
