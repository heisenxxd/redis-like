//go:build wireinject
// +build wireinject

package container

import (
	"redis-like/internal/handler"
	"redis-like/internal/persistence"
	"redis-like/internal/protocol"
	"redis-like/internal/services"
	"redis-like/internal/storage"

	"github.com/google/wire"
)

func InitializeContainer(opt persistence.AOFProviderOption) (*Container, func(), error) {
	wire.Build(
		storage.NewStorage,
		persistence.NewAOFProvider,
		protocol.NewParser,
		services.NewCommandHandler,
		services.NewStats,
		handler.NewTCPHandler,
		NewContainer,
	)
	return nil, nil, nil
}

