package library

import (
	"context"
	"encoding/json"
	"iter"

	"github.com/project/library/internal/entity"
	"github.com/project/library/internal/usecase/repository"
)

func (l *libraryImpl) RegisterAuthor(ctx context.Context, authorName string) (entity.Author, error) {
	var author entity.Author
	err := l.transactor.WithTx(ctx, func(ctx context.Context) (txErr error) {
		author, txErr = l.authorRepository.RegisterAuthor(ctx,
			entity.Author{ID: "", Name: authorName})
		if txErr != nil {
			return
		}
		var authorJSON []byte
		authorJSON, txErr = json.Marshal(author)
		if txErr != nil {
			return
		}
		key := author.ID + "_" + repository.OutboxKindAuthor.String()
		txErr = l.outboxRepository.SendMessage(ctx, key, repository.OutboxKindAuthor, authorJSON)
		return
	})

	if err != nil {
		return entity.Author{}, err
	}

	return author, err
}

func (l *libraryImpl) ChangeAuthorInfo(ctx context.Context, authorID string, newAuthorName string) error {
	return l.authorRepository.ChangeAuthorInfo(ctx, authorID,
		entity.Author{ID: authorID, Name: newAuthorName})
}

func (l *libraryImpl) GetAuthorInfo(ctx context.Context, authorID string) (entity.Author, error) {
	return l.authorRepository.GetAuthorInfo(ctx, authorID)
}

func (l *libraryImpl) GetAuthorBooks(ctx context.Context, authorID string) (iter.Seq2[entity.Book, error], error) {
	return l.authorRepository.GetAuthorBooks(ctx, authorID)
}
