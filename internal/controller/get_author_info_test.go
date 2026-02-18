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

func Test_implementation_GetAuthorInfo(t *testing.T) {
	t.Parallel()
	id := uuid.NewString()
	simpleGetAuthorInfoRequest := &library.GetAuthorInfoRequest{
		Id: id,
	}
	type fields struct {
		logger        *zap.Logger
		booksUseCase  usecaselibrary.BooksUseCase
		authorUseCase usecaselibrary.AuthorUseCase
	}
	type args struct {
		ctx     context.Context
		request *library.GetAuthorInfoRequest
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *library.GetAuthorInfoResponse
		wantErr bool
	}{
		{
			name:    "validation error",
			fields:  fields{zap.NewNop(), nil, nil},
			args:    args{context.TODO(), &library.GetAuthorInfoRequest{}},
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
			args:    args{context.TODO(), simpleGetAuthorInfoRequest},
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
			args: args{context.TODO(), simpleGetAuthorInfoRequest},
			want: &library.GetAuthorInfoResponse{
				Id:   id,
				Name: "author",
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
			got, err := i.GetAuthorInfo(tt.args.ctx, tt.args.request)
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
