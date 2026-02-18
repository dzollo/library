package controller

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/project/library/generated/api/library"
)

func (i *implementation) RegisterAuthor(ctx context.Context, request *library.RegisterAuthorRequest) (*library.RegisterAuthorResponse, error) {
	if err := request.ValidateAll(); err != nil {
		i.logger.Error(err.Error())
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	author, err := i.authorUseCase.RegisterAuthor(ctx, request.GetName())

	if err != nil {
		i.logger.Error(err.Error())
		return nil, i.convertErr(err)
	}

	i.logger.Info("registered author successfully")
	return &library.RegisterAuthorResponse{
		Id: author.ID,
	}, nil
}
