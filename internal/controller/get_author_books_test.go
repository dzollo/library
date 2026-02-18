package controller

import (
	"testing"

	"github.com/project/library/generated/api/library"
	usecaselibrary "github.com/project/library/internal/usecase/library"
	"go.uber.org/zap"
)

func Test_implementation_GetAuthorBooks(t *testing.T) {
	t.Parallel()
	type fields struct {
		logger        *zap.Logger
		booksUseCase  usecaselibrary.BooksUseCase
		authorUseCase usecaselibrary.AuthorUseCase
	}
	type args struct {
		request *library.GetAuthorBooksRequest
		server  library.Library_GetAuthorBooksServer
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name:   "validation error",
			fields: fields{zap.NewNop(), nil, nil},
			args: args{
				request: &library.GetAuthorBooksRequest{},
				server:  nil,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			i := &implementation{
				logger:        tt.fields.logger,
				booksUseCase:  tt.fields.booksUseCase,
				authorUseCase: tt.fields.authorUseCase,
			}
			if err := i.GetAuthorBooks(tt.args.request, tt.args.server); (err != nil) != tt.wantErr {
				t.Errorf("GetAuthorBooks() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
