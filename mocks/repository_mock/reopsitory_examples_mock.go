package repository_mock

import (
	"context"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/project/library/internal/entity"
	"github.com/project/library/internal/usecase/repository"
	"go.uber.org/mock/gomock"
)

func NaiveBookRepository(t *testing.T) repository.BooksRepository {
	t.Helper()
	ctrl := gomock.NewController(t)
	naiveBookRepository := NewMockBooksRepository(ctrl)
	naiveBookRepository.EXPECT().
		GetBookInfo(gomock.Any(), gomock.Any()).
		Return(entity.Book{}, nil).
		AnyTimes()
	naiveBookRepository.EXPECT().
		AddBook(gomock.Any(), gomock.Any()).
		Return(entity.Book{}, nil).
		AnyTimes()
	naiveBookRepository.EXPECT().
		UpdateBook(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil).
		AnyTimes()
	return naiveBookRepository
}

func NaiveAuthorRepository(t *testing.T) repository.AuthorRepository {
	t.Helper()
	ctrl := gomock.NewController(t)
	naiveAuthorRepository := NewMockAuthorRepository(ctrl)
	naiveAuthorRepository.EXPECT().
		GetAuthorBooks(gomock.Any(), gomock.Any()).
		Return(nil, nil).
		AnyTimes()
	naiveAuthorRepository.EXPECT().
		RegisterAuthor(gomock.Any(), gomock.Any()).
		Return(entity.Author{}, nil).
		AnyTimes()
	naiveAuthorRepository.EXPECT().
		ChangeAuthorInfo(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil).
		AnyTimes()
	naiveAuthorRepository.EXPECT().
		GetAuthorInfo(gomock.Any(), gomock.Any()).
		Return(entity.Author{}, nil).
		AnyTimes()
	return naiveAuthorRepository
}

func NaiveOutboxRepository(t *testing.T) repository.OutboxRepository {
	t.Helper()
	ctrl := gomock.NewController(t)
	naiveOutboxRepository := NewMockOutboxRepository(ctrl)
	naiveOutboxRepository.EXPECT().
		SendMessage(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil).
		AnyTimes()
	return naiveOutboxRepository
}

func BrokenOutboxRepository(t *testing.T, brokenSendMessage, brokenGetMessages, brokenMarkAsProcessed bool) repository.OutboxRepository {
	t.Helper()
	ctrl := gomock.NewController(t)
	naiveOutboxRepository := NewMockOutboxRepository(ctrl)
	naiveOutboxRepository.EXPECT().
		SendMessage(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ string, _ repository.OutboxKind, _ []byte) error {
			if brokenSendMessage {
				return errors.New("error")
			}
			return nil
		}).
		AnyTimes()
	naiveOutboxRepository.EXPECT().
		GetMessages(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ int, _ time.Duration) ([]repository.OutboxData, error) {
			if brokenGetMessages {
				return nil, errors.New("error")
			}
			return []repository.OutboxData{
				{
					IdempotencyKey: "",
					Kind:           0,
					RawData:        nil,
				},
			}, nil
		}).
		AnyTimes()
	naiveOutboxRepository.EXPECT().
		MarkAsProcessed(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ []string) error {
			if brokenMarkAsProcessed {
				return errors.New("error")
			}
			return nil
		}).
		AnyTimes()
	return naiveOutboxRepository
}

func NaiveTransactor(t *testing.T) repository.Transactor {
	t.Helper()
	ctrl := gomock.NewController(t)
	naiveTransactor := NewMockTransactor(ctrl)
	naiveTransactor.EXPECT().
		WithTx(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, f func(context.Context) error) error {
			return f(ctx)
		}).
		AnyTimes()
	return naiveTransactor
}
