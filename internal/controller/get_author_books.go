package controller

import (
	"github.com/project/library/generated/api/library"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *implementation) GetAuthorBooks(request *library.GetAuthorBooksRequest, server library.Library_GetAuthorBooksServer) error {
	if err := request.ValidateAll(); err != nil {
		i.logger.Error(err.Error())
		return status.Error(codes.InvalidArgument, err.Error())
	}
	books, err := i.authorUseCase.GetAuthorBooks(server.Context(), request.GetAuthorId())
	if err != nil {
		i.logger.Error(err.Error())
		return err
	}
	i.logger.Info("begin sending books")
	for book, err := range books {
		if err != nil {
			i.logger.Error(err.Error())
			return err
		}
		err := server.Send(&library.Book{
			Id:        book.ID,
			Name:      book.Name,
			AuthorIds: book.AuthorIDs,
			CreatedAt: timestamppb.New(book.CreatedAt),
			UpdatedAt: timestamppb.New(book.UpdatedAt),
		})
		if err != nil {
			i.logger.Error(err.Error())
			return err
		}
		i.logger.Info("sent book", zap.Any("book", book))
	}
	i.logger.Info("finished sending books")
	return nil
}
