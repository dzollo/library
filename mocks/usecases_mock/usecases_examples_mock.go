package usecases_mock

import (
	"context"
	"iter"
	"testing"

	"github.com/project/library/internal/entity"
	"github.com/project/library/internal/usecase/library"
	"go.uber.org/mock/gomock"
)

func BrokenBookUseCase(t *testing.T) library.BooksUseCase {
	t.Helper()
	ctrl := gomock.NewController(t)
	brokenBookUseCase := NewMockBooksUseCase(ctrl)
	brokenBookUseCase.EXPECT().
		AddBook(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(entity.Book{}, entity.ErrBookNotFound).
		AnyTimes()
	brokenBookUseCase.EXPECT().
		UpdateBook(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(entity.ErrBookNotFound).
		AnyTimes()
	brokenBookUseCase.EXPECT().GetBookInfo(gomock.Any(), gomock.Any()).
		Return(entity.Book{}, entity.ErrBookNotFound).
		AnyTimes()
	return brokenBookUseCase
}

func NaiveBookUseCase(t *testing.T) library.BooksUseCase {
	t.Helper()
	ctrl := gomock.NewController(t)
	naiveBookUseCase := NewMockBooksUseCase(ctrl)
	naiveBookUseCase.EXPECT().
		AddBook(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(entity.Book{}, nil).
		AnyTimes()
	naiveBookUseCase.EXPECT().
		UpdateBook(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil).
		AnyTimes()
	naiveBookUseCase.EXPECT().GetBookInfo(gomock.Any(), gomock.Any()).
		Return(entity.Book{}, nil).
		AnyTimes()
	return naiveBookUseCase
}

func BrokenAuthorUseCase(t *testing.T) library.AuthorUseCase {
	t.Helper()
	ctrl := gomock.NewController(t)
	brokenAuthorUseCase := NewMockAuthorUseCase(ctrl)
	brokenAuthorUseCase.EXPECT().
		RegisterAuthor(gomock.Any(), gomock.Any()).
		Return(entity.Author{}, entity.ErrAuthorNotFound).
		AnyTimes()
	brokenAuthorUseCase.EXPECT().
		ChangeAuthorInfo(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(entity.ErrAuthorNotFound).
		AnyTimes()
	brokenAuthorUseCase.EXPECT().
		GetAuthorBooks(gomock.Any(), gomock.Any()).
		Return(nil, entity.ErrAuthorNotFound).
		AnyTimes()
	brokenAuthorUseCase.EXPECT().
		GetAuthorInfo(gomock.Any(), gomock.Any()).
		Return(entity.Author{}, entity.ErrAuthorNotFound).
		AnyTimes()
	return brokenAuthorUseCase
}
func NaiveAuthorUseCase(t *testing.T) library.AuthorUseCase {
	t.Helper()
	ctrl := gomock.NewController(t)
	naiveAuthorUseCase := NewMockAuthorUseCase(ctrl)
	naiveAuthorUseCase.EXPECT().
		RegisterAuthor(gomock.Any(), gomock.Any()).
		Return(
			entity.Author{
				ID:   "",
				Name: "author",
			},
			nil,
		).
		AnyTimes()
	naiveAuthorUseCase.EXPECT().
		ChangeAuthorInfo(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil).
		AnyTimes()
	naiveAuthorUseCase.EXPECT().
		GetAuthorBooks(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ string) (iter.Seq2[entity.Book, error], error) {
			return func(yield func(entity.Book, error) bool) {
				if (!yield(entity.Book{}, nil)) {
					return
				}
			}, nil
		}).
		AnyTimes()
	naiveAuthorUseCase.EXPECT().
		GetAuthorInfo(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, s string) (entity.Author, error) {
			return entity.Author{
				ID:   s,
				Name: "author",
			}, nil
		}).
		AnyTimes()
	return naiveAuthorUseCase
}
