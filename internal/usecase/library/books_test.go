package library

import (
	"context"
	"reflect"
	"testing"

	"github.com/project/library/internal/entity"
	"github.com/project/library/internal/usecase/repository"
	"github.com/project/library/mocks/repository_mock"
	"go.uber.org/zap"
)

func Test_libraryImpl_AddBook(t *testing.T) {
	t.Parallel()
	type fields struct {
		logger           *zap.Logger
		authorRepository repository.AuthorRepository
		booksRepository  repository.BooksRepository
		outboxRepository repository.OutboxRepository
		transactor       repository.Transactor
	}
	type args struct {
		ctx       context.Context
		name      string
		authorIDs []string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    entity.Book
		wantErr bool
	}{
		{
			name: "just run",
			fields: fields{
				logger:           zap.NewNop(),
				authorRepository: repository_mock.NaiveAuthorRepository(t),
				booksRepository:  repository_mock.NaiveBookRepository(t),
				outboxRepository: repository_mock.NaiveOutboxRepository(t),
				transactor:       repository_mock.NaiveTransactor(t),
			},
			args: args{
				ctx:       context.TODO(),
				name:      "",
				authorIDs: nil,
			},
			want:    entity.Book{},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			l := &libraryImpl{
				logger:           tt.fields.logger,
				authorRepository: tt.fields.authorRepository,
				booksRepository:  tt.fields.booksRepository,
				outboxRepository: tt.fields.outboxRepository,
				transactor:       tt.fields.transactor,
			}
			got, err := l.AddBook(tt.args.ctx, tt.args.name, tt.args.authorIDs)
			if (err != nil) != tt.wantErr {
				t.Errorf("AddBook() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AddBook() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_libraryImpl_GetBookInfo(t *testing.T) {
	t.Parallel()
	type fields struct {
		logger           *zap.Logger
		authorRepository repository.AuthorRepository
		booksRepository  repository.BooksRepository
		outboxRepository repository.OutboxRepository
		transactor       repository.Transactor
	}
	type args struct {
		ctx    context.Context
		bookID string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    entity.Book
		wantErr bool
	}{
		{
			name: "just run",
			fields: fields{
				logger:           zap.NewNop(),
				authorRepository: repository_mock.NaiveAuthorRepository(t),
				booksRepository:  repository_mock.NaiveBookRepository(t),
				outboxRepository: repository_mock.NaiveOutboxRepository(t),
				transactor:       repository_mock.NaiveTransactor(t),
			},
			args: args{
				ctx:    context.TODO(),
				bookID: "",
			},
			want:    entity.Book{},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			l := &libraryImpl{
				logger:           tt.fields.logger,
				authorRepository: tt.fields.authorRepository,
				booksRepository:  tt.fields.booksRepository,
				outboxRepository: tt.fields.outboxRepository,
				transactor:       tt.fields.transactor,
			}
			got, err := l.GetBookInfo(tt.args.ctx, tt.args.bookID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetBookInfo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetBookInfo() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_libraryImpl_UpdateBook(t *testing.T) {
	t.Parallel()
	type fields struct {
		logger           *zap.Logger
		authorRepository repository.AuthorRepository
		booksRepository  repository.BooksRepository
		outboxRepository repository.OutboxRepository
		transactor       repository.Transactor
	}
	type args struct {
		ctx       context.Context
		bookID    string
		name      string
		authorIDs []string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "just run",
			fields: fields{
				logger:           zap.NewNop(),
				authorRepository: repository_mock.NaiveAuthorRepository(t),
				booksRepository:  repository_mock.NaiveBookRepository(t),
				outboxRepository: repository_mock.NaiveOutboxRepository(t),
				transactor:       repository_mock.NaiveTransactor(t),
			},
			args: args{
				ctx:    context.TODO(),
				bookID: "",
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			l := &libraryImpl{
				logger:           tt.fields.logger,
				authorRepository: tt.fields.authorRepository,
				booksRepository:  tt.fields.booksRepository,
				outboxRepository: tt.fields.outboxRepository,
				transactor:       tt.fields.transactor,
			}
			if err := l.UpdateBook(tt.args.ctx, tt.args.bookID, tt.args.name, tt.args.authorIDs); (err != nil) != tt.wantErr {
				t.Errorf("UpdateBook() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
