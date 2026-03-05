package persistence

import "redis-like/internal/repository"

type AOFProviderOption struct {
	EnableAOF bool
	FilePath string
}

func NewAOFProvider(opt AOFProviderOption) (repository.Persistence, error) {
	if !opt.EnableAOF {
		return nil, nil
	}
	return NewAOF(opt.FilePath)
}
