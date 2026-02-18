package controller

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/project/library/generated/api/library"
)

func (i *implementation) ChangeAuthorInfo(ctx context.Context, request *library.ChangeAuthorInfoRequest) (*library.ChangeAuthorInfoResponse, error) {
	if err := request.ValidateAll(); err != nil {
		i.logger.Error(err.Error())
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	err := i.authorUseCase.ChangeAuthorInfo(ctx, request.GetId(), request.GetName())

	if err != nil {
		i.logger.Error(err.Error())
		return nil, i.convertErr(err)
	}

	i.logger.Info("change author info success")
	return &library.ChangeAuthorInfoResponse{}, nil
}
