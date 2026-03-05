package repository

import "context"

type Persistence interface {
	Append(ctx context.Context, command string, args []string) error
	Replay(ctx context.Context, storage KeyValue) error
	Close() error
}