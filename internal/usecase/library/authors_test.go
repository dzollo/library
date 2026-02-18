package library

import (
	"context"
	"iter"
	"reflect"
	"testing"

	"github.com/project/library/internal/entity"
	"github.com/project/library/internal/usecase/repository"
	"github.com/project/library/mocks/repository_mock"
	"go.uber.org/zap"
)

func Test_libraryImpl_ChangeAuthorInfo(t *testing.T) {
	t.Parallel()
	type fields struct {
		logger           *zap.Logger
		authorRepository repository.AuthorRepository
		booksRepository  repository.BooksRepository
		outboxRepository repository.OutboxRepository
		transactor       repository.Transactor
	}
	type args struct {
		ctx           context.Context
		authorID      string
		newAuthorName string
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
				outboxRepository: nil,
				transactor:       nil,
			},
			args: args{
				ctx:           context.TODO(),
				authorID:      "",
				newAuthorName: "",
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
			if err := l.ChangeAuthorInfo(tt.args.ctx, tt.args.authorID, tt.args.newAuthorName); (err != nil) != tt.wantErr {
				t.Errorf("ChangeAuthorInfo() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_libraryImpl_GetAuthorBooks(t *testing.T) {
	t.Parallel()
	type fields struct {
		logger           *zap.Logger
		authorRepository repository.AuthorRepository
		booksRepository  repository.BooksRepository
		outboxRepository repository.OutboxRepository
		transactor       repository.Transactor
	}
	type args struct {
		ctx      context.Context
		authorID string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    iter.Seq2[entity.Book, error]
		wantErr bool
	}{
		{
			name: "just run",
			fields: fields{
				logger:           zap.NewNop(),
				authorRepository: repository_mock.NaiveAuthorRepository(t),
				booksRepository:  repository_mock.NaiveBookRepository(t),
				outboxRepository: nil,
				transactor:       nil,
			},
			args: args{
				ctx:      context.TODO(),
				authorID: "",
			},
			want:    nil,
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
			got, err := l.GetAuthorBooks(tt.args.ctx, tt.args.authorID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetAuthorBooks() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetAuthorBooks() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_libraryImpl_GetAuthorInfo(t *testing.T) {
	t.Parallel()
	type fields struct {
		logger           *zap.Logger
		authorRepository repository.AuthorRepository
		booksRepository  repository.BooksRepository
		outboxRepository repository.OutboxRepository
		transactor       repository.Transactor
	}
	type args struct {
		ctx      context.Context
		authorID string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    entity.Author
		wantErr bool
	}{
		{
			name: "just run",
			fields: fields{
				logger:           zap.NewNop(),
				authorRepository: repository_mock.NaiveAuthorRepository(t),
				booksRepository:  repository_mock.NaiveBookRepository(t),
				outboxRepository: nil,
				transactor:       nil,
			},
			args: args{
				ctx:      context.TODO(),
				authorID: "",
			},
			want:    entity.Author{},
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
			got, err := l.GetAuthorInfo(tt.args.ctx, tt.args.authorID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetAuthorInfo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetAuthorInfo() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_libraryImpl_RegisterAuthor(t *testing.T) {
	t.Parallel()
	type fields struct {
		logger           *zap.Logger
		authorRepository repository.AuthorRepository
		booksRepository  repository.BooksRepository
		outboxRepository repository.OutboxRepository
		transactor       repository.Transactor
	}
	type args struct {
		ctx        context.Context
		authorName string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    entity.Author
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
				ctx:        context.TODO(),
				authorName: "",
			},
			want:    entity.Author{},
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
			got, err := l.RegisterAuthor(tt.args.ctx, tt.args.authorName)
			if (err != nil) != tt.wantErr {
				t.Errorf("RegisterAuthor() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RegisterAuthor() got = %v, want %v", got, tt.want)
			}
		})
	}
}
