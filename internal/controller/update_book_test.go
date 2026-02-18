package controller

import (
	"context"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/project/library/generated/api/library"
	usecaselibrary "github.com/project/library/internal/usecase/library"
	"github.com/project/library/mocks/usecases_mock"
	"go.uber.org/zap"
)

func Test_implementation_UpdateBook(t *testing.T) {
	t.Parallel()
	simpleBookUpdateRequest := &library.UpdateBookRequest{
		Id:        uuid.NewString(),
		Name:      "book",
		AuthorIds: nil,
	}
	type fields struct {
		logger        *zap.Logger
		booksUseCase  usecaselibrary.BooksUseCase
		authorUseCase usecaselibrary.AuthorUseCase
	}
	type args struct {
		ctx     context.Context
		request *library.UpdateBookRequest
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *library.UpdateBookResponse
		wantErr bool
	}{
		{
			name:    "validation error",
			fields:  fields{zap.NewNop(), nil, nil},
			args:    args{context.TODO(), &library.UpdateBookRequest{}},
			want:    nil,
			wantErr: true,
		},
		{
			name: "use-case error",
			fields: fields{
				zap.NewNop(),
				usecases_mock.BrokenBookUseCase(t),
				nil,
			},
			args:    args{context.TODO(), simpleBookUpdateRequest},
			want:    nil,
			wantErr: true,
		},
		{
			name: "correct",
			fields: fields{
				zap.NewNop(),
				usecases_mock.NaiveBookUseCase(t),
				nil,
			},
			args:    args{context.TODO(), simpleBookUpdateRequest},
			want:    &library.UpdateBookResponse{},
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
			got, err := i.UpdateBook(tt.args.ctx, tt.args.request)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateBook() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("UpdateBook() got = %v, want %v", got, tt.want)
			}
		})
	}
}
