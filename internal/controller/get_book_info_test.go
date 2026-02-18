package controller

import (
	"context"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/project/library/generated/api/library"
	"github.com/project/library/internal/entity"
	usecaselibrary "github.com/project/library/internal/usecase/library"
	"github.com/project/library/mocks/usecases_mock"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func Test_implementation_GetBookInfo(t *testing.T) {
	t.Parallel()
	simpleGetBookInfoRequest := &library.GetBookInfoRequest{
		Id: uuid.NewString(),
	}
	type fields struct {
		logger        *zap.Logger
		booksUseCase  usecaselibrary.BooksUseCase
		authorUseCase usecaselibrary.AuthorUseCase
	}
	type args struct {
		ctx     context.Context
		request *library.GetBookInfoRequest
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *library.GetBookInfoResponse
		wantErr bool
	}{
		{
			name:    "validation error",
			fields:  fields{zap.NewNop(), nil, nil},
			args:    args{context.TODO(), &library.GetBookInfoRequest{}},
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
			args:    args{context.TODO(), simpleGetBookInfoRequest},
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
			args: args{context.TODO(), simpleGetBookInfoRequest},
			want: &library.GetBookInfoResponse{
				Book: &library.Book{
					Id:        "",
					Name:      "",
					AuthorIds: nil,
					CreatedAt: timestamppb.New(entity.Book{}.CreatedAt),
					UpdatedAt: timestamppb.New(entity.Book{}.UpdatedAt),
				},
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
			got, err := i.GetBookInfo(tt.args.ctx, tt.args.request)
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
