package controller

import (
	"context"
	"reflect"
	"testing"

	"github.com/project/library/generated/api/library"
	usecaselibrary "github.com/project/library/internal/usecase/library"
	"github.com/project/library/mocks/usecases_mock"
	"go.uber.org/zap"
)

func Test_implementation_RegisterAuthor(t *testing.T) {
	t.Parallel()
	simpleRegisterAuthorRequest := &library.RegisterAuthorRequest{
		Name: "author",
	}
	type fields struct {
		logger        *zap.Logger
		booksUseCase  usecaselibrary.BooksUseCase
		authorUseCase usecaselibrary.AuthorUseCase
	}
	type args struct {
		ctx     context.Context
		request *library.RegisterAuthorRequest
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *library.RegisterAuthorResponse
		wantErr bool
	}{
		{
			name:    "validation error",
			fields:  fields{zap.NewNop(), nil, nil},
			args:    args{context.TODO(), &library.RegisterAuthorRequest{}},
			want:    nil,
			wantErr: true,
		},
		{
			name: "use-case error",
			fields: fields{
				zap.NewNop(),
				nil,
				usecases_mock.BrokenAuthorUseCase(t),
			},
			args:    args{context.TODO(), simpleRegisterAuthorRequest},
			want:    nil,
			wantErr: true,
		},
		{
			name: "correct",
			fields: fields{
				zap.NewNop(),
				nil,
				usecases_mock.NaiveAuthorUseCase(t),
			},
			args: args{context.TODO(), simpleRegisterAuthorRequest},
			want: &library.RegisterAuthorResponse{
				Id: "",
			},
			wantErr: false,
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
			got, err := i.RegisterAuthor(tt.args.ctx, tt.args.request)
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
