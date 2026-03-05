package container

import (
	"redis-like/internal/handler"
	"redis-like/internal/protocol"
	"redis-like/internal/repository"
	"redis-like/internal/services"
)

type Container struct {
	Storage repository.KeyValue
	Persistence repository.Persistence
	CommandHandler *services.CommandHandler
	TCPHandler *handler.TCPHandler
	Parser *protocol.Parser
}

func NewContainer(Storage repository.KeyValue, Persistence repository.Persistence, CommandHandler *services.CommandHandler, TCPHandler *handler.TCPHandler, Parser *protocol.Parser) *Container {
	return &Container{
		Storage: Storage,
		Persistence: Persistence,
		CommandHandler: CommandHandler,
		TCPHandler: TCPHandler,
		Parser: Parser,
	}
}

func (c *Container) Close() error {
	if c.Persistence != nil {
		c.Persistence.Close()
	}
	return nil
}