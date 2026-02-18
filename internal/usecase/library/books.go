package library

import (
	"context"
	"encoding/json"

	"github.com/project/library/internal/entity"
	"github.com/project/library/internal/usecase/repository"
)

func (l *libraryImpl) AddBook(ctx context.Context, name string, authorIDs []string) (entity.Book, error) {
	var book entity.Book
	err := l.transactor.WithTx(ctx, func(ctx context.Context) (txErr error) {
		book, txErr = l.booksRepository.AddBook(ctx,
			entity.Book{ID: "", Name: name, AuthorIDs: authorIDs})
		if txErr != nil {
			return
		}
		var bookJSON []byte
		bookJSON, txErr = json.Marshal(book)
		if txErr != nil {
			return
		}
		key := book.ID + "_" + repository.OutboxKindBook.String()
		txErr = l.outboxRepository.SendMessage(ctx, key, repository.OutboxKindBook, bookJSON)
		return
	})

	if err != nil {
		return entity.Book{}, err
	}

	return book, err
}

func (l *libraryImpl) UpdateBook(ctx context.Context, bookID string, name string, authorIDs []string) error {
	return l.booksRepository.UpdateBook(ctx, bookID,
		entity.Book{ID: bookID, Name: name, AuthorIDs: authorIDs})
}

func (l *libraryImpl) GetBookInfo(ctx context.Context, bookID string) (entity.Book, error) {
	return l.booksRepository.GetBookInfo(ctx, bookID)
}
