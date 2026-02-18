package outbox

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/project/library/config"
	"github.com/project/library/internal/usecase/repository"
	"github.com/project/library/mocks/repository_mock"
	"go.uber.org/zap"
)

func TestNew(t *testing.T) {
	t.Parallel()
	type args struct {
		logger           *zap.Logger
		outboxRepository repository.OutboxRepository
		globalHandler    GlobalHandler
		cfg              *config.Config
		transactor       repository.Transactor
	}
	tests := []struct {
		name string
		args args
		want *outboxImpl
	}{
		{
			name: "new",
			args: args{
				logger:           nil,
				outboxRepository: nil,
				globalHandler:    nil,
				cfg:              nil,
				transactor:       nil,
			},
			want: &outboxImpl{
				logger:           nil,
				outboxRepository: nil,
				globalHandler:    nil,
				cfg:              nil,
				transactor:       nil,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := New(tt.args.logger, tt.args.outboxRepository, tt.args.globalHandler, tt.args.cfg, tt.args.transactor); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("New() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_outboxImpl_Start(t *testing.T) {
	t.Parallel()
	type fields struct {
		logger           *zap.Logger
		outboxRepository repository.OutboxRepository
		globalHandler    GlobalHandler
		cfg              *config.Config
		transactor       repository.Transactor
	}
	type args struct {
		workers       int
		batchSize     int
		waitTime      time.Duration
		inProgressTTL time.Duration
	}
	tests := []struct {
		name   string
		fields fields
		args   args
	}{
		{
			name: "closing test",
			fields: fields{
				logger:           zap.NewNop(),
				outboxRepository: repository_mock.NaiveOutboxRepository(t),
				globalHandler: func(kind repository.OutboxKind) (KindHandler, error) {
					return func(ctx context.Context, data []byte) error {
						return nil
					}, nil
				},
				cfg: &config.Config{
					GRPC: config.GRPC{},
					PG:   config.PG{},
					Outbox: config.Outbox{
						Enabled: true,
					},
				},
				transactor: repository_mock.NaiveTransactor(t),
			},
			args: args{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o := &outboxImpl{
				logger:           tt.fields.logger,
				outboxRepository: tt.fields.outboxRepository,
				globalHandler:    tt.fields.globalHandler,
				cfg:              tt.fields.cfg,
				transactor:       tt.fields.transactor,
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			o.Start(ctx, tt.args.workers, tt.args.batchSize, tt.args.waitTime, tt.args.inProgressTTL)
			cancel()
		})
	}
}

func Test_outboxImpl_worker(t *testing.T) {
	t.Parallel()
	handlerError := errors.New("handler error")
	type fields struct {
		logger           *zap.Logger
		outboxRepository repository.OutboxRepository
		globalHandler    GlobalHandler
		cfg              *config.Config
		transactor       repository.Transactor
	}
	type args struct {
		ctx           context.Context
		wg            *sync.WaitGroup
		batchSize     int
		waitTIme      time.Duration
		inProgressTTL time.Duration
	}
	tests := []struct {
		name   string
		fields fields
		args   args
	}{
		{
			name: "fail GetMessage",
			fields: fields{
				logger:           zap.NewNop(),
				outboxRepository: repository_mock.BrokenOutboxRepository(t, true, true, true),
				globalHandler: func(kind repository.OutboxKind) (KindHandler, error) {
					return func(ctx context.Context, data []byte) error {
						return handlerError
					}, handlerError
				},
				cfg: &config.Config{
					GRPC: config.GRPC{},
					PG:   config.PG{},
					Outbox: config.Outbox{
						Enabled: true,
					},
				},
				transactor: repository_mock.NaiveTransactor(t),
			},
			args: args{
				ctx:           nil,
				wg:            new(sync.WaitGroup),
				batchSize:     0,
				waitTIme:      0,
				inProgressTTL: 0,
			},
		},
		{
			name: "fail kind handler",
			fields: fields{
				logger:           zap.NewNop(),
				outboxRepository: repository_mock.BrokenOutboxRepository(t, false, false, false),
				globalHandler: func(kind repository.OutboxKind) (KindHandler, error) {
					return func(ctx context.Context, data []byte) error {
						return handlerError
					}, nil
				},
				cfg: &config.Config{
					GRPC: config.GRPC{},
					PG:   config.PG{},
					Outbox: config.Outbox{
						Enabled: true,
					},
				},
				transactor: repository_mock.NaiveTransactor(t),
			},
			args: args{
				ctx:           nil,
				wg:            new(sync.WaitGroup),
				batchSize:     0,
				waitTIme:      0,
				inProgressTTL: 0,
			},
		},
		{
			name: "fail MarkAsProcessed",
			fields: fields{
				logger:           zap.NewNop(),
				outboxRepository: repository_mock.BrokenOutboxRepository(t, false, false, true),
				globalHandler: func(kind repository.OutboxKind) (KindHandler, error) {
					return func(ctx context.Context, data []byte) error {
						return handlerError
					}, handlerError
				},
				cfg: &config.Config{
					GRPC: config.GRPC{},
					PG:   config.PG{},
					Outbox: config.Outbox{
						Enabled: true,
					},
				},
				transactor: repository_mock.NaiveTransactor(t),
			},
			args: args{
				ctx:           nil,
				wg:            new(sync.WaitGroup),
				batchSize:     0,
				waitTIme:      0,
				inProgressTTL: 0,
			},
		},
		{
			name: "no fail",
			fields: fields{
				logger:           zap.NewNop(),
				outboxRepository: repository_mock.BrokenOutboxRepository(t, false, false, false),
				globalHandler: func(kind repository.OutboxKind) (KindHandler, error) {
					return func(ctx context.Context, data []byte) error {
						return nil
					}, nil
				},
				cfg: &config.Config{
					GRPC: config.GRPC{},
					PG:   config.PG{},
					Outbox: config.Outbox{
						Enabled: true,
					},
				},
				transactor: repository_mock.NaiveTransactor(t),
			},
			args: args{
				ctx:           nil,
				wg:            new(sync.WaitGroup),
				batchSize:     0,
				waitTIme:      0,
				inProgressTTL: 0,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o := &outboxImpl{
				logger:           tt.fields.logger,
				outboxRepository: tt.fields.outboxRepository,
				globalHandler:    tt.fields.globalHandler,
				cfg:              tt.fields.cfg,
				transactor:       tt.fields.transactor,
			}
			ctx, cancel := context.WithTimeout(context.TODO(), time.Second)
			tt.args.wg.Add(1)
			o.worker(ctx, tt.args.wg, tt.args.batchSize, tt.args.waitTIme, tt.args.inProgressTTL)
			cancel()
		})
	}
}
