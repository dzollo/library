//go:generate go run go.uber.org/mock/mockgen@latest -typed -package=usecases_mock -source=interfaces.go -destination=../../../mocks/usecases_mock/usecases_mock.go
package library

import (
	"context"
	"iter"

	"github.com/project/library/internal/entity"
	"github.com/project/library/internal/usecase/repository"
	"go.uber.org/zap"
)

type (
	AuthorUseCase interface {
		RegisterAuthor(ctx context.Context, authorName string) (entity.Author, error)
		ChangeAuthorInfo(ctx context.Context, authorID string, newAuthorName string) error
		GetAuthorInfo(ctx context.Context, authorID string) (entity.Author, error)
		GetAuthorBooks(ctx context.Context, authorID string) (iter.Seq2[entity.Book, error], error)
	}

	BooksUseCase interface {
		AddBook(ctx context.Context, name string, authorIDs []string) (entity.Book, error)
		UpdateBook(ctx context.Context, bookID string, name string, authorIDs []string) error
		GetBookInfo(ctx context.Context, bookID string) (entity.Book, error)
	}
)

var _ AuthorUseCase = (*libraryImpl)(nil)
var _ BooksUseCase = (*libraryImpl)(nil)

type libraryImpl struct {
	logger           *zap.Logger
	authorRepository repository.AuthorRepository
	booksRepository  repository.BooksRepository
	outboxRepository repository.OutboxRepository
	transactor       repository.Transactor
}

//goland:noinspection GoExportedFuncWithUnexportedType
func New(
	logger *zap.Logger,
	authorRepository repository.AuthorRepository,
	booksRepository repository.BooksRepository,
	outboxRepository repository.OutboxRepository,
	transactor repository.Transactor,
) *libraryImpl {
	return &libraryImpl{
		logger:           logger,
		authorRepository: authorRepository,
		booksRepository:  booksRepository,
		outboxRepository: outboxRepository,
		transactor:       transactor,
	}
}
