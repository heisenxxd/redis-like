package repository

import "context"

type KeyValue interface {
	Set(ctx context.Context, key, value string)
	Get(ctx context.Context, key string) (string, bool)
	Delete(ctx context.Context, key string) int
	Expire(ctx context.Context, key string, duration int) bool
	TTL(ctx context.Context, key string) int64
	Persist(ctx context.Context, key string) bool
	Keys(ctx context.Context, pattern string) []string
	Exists(ctx context.Context, key string) bool
	Size(ctx context.Context) int
	StartCleanup(interval int64)
	StopCleanup()
}
