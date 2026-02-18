package controller

import (
	"context"

	"github.com/project/library/generated/api/library"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *implementation) AddBook(ctx context.Context, request *library.AddBookRequest) (*library.AddBookResponse, error) {
	if err := request.ValidateAll(); err != nil {
		i.logger.Error(err.Error())
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	book, err := i.booksUseCase.AddBook(ctx, request.GetName(), request.GetAuthorIds())

	if err != nil {
		i.logger.Error(err.Error())
		return nil, i.convertErr(err)
	}

	i.logger.Info("add book success")
	return &library.AddBookResponse{
		Book: &library.Book{
			Id:        book.ID,
			Name:      book.Name,
			AuthorIds: book.AuthorIDs,
			CreatedAt: timestamppb.New(book.CreatedAt),
			UpdatedAt: timestamppb.New(book.UpdatedAt),
		},
	}, nil
}
