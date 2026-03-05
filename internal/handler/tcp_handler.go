package handler

import (
	"bufio"
	"context"
	"log"
	"net"
	"redis-like/internal/command"
	"redis-like/internal/protocol"
	"redis-like/internal/services"
	"time"
)

type TCPHandler struct {
	commandHandler *services.CommandHandler
	parser          *protocol.Parser
}

func NewTCPHandler(commandHandler *services.CommandHandler, parser *protocol.Parser) *TCPHandler {
	return &TCPHandler{
		commandHandler: commandHandler,
		parser:          parser,
	}
}

func (h *TCPHandler) HandleConnection(conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	
	for scanner.Scan() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		
		line := scanner.Text()
		if line == "" {
			cancel()
			continue
		}

		cmd, err := h.parser.ParserCommand(line)
		if err != nil {
			response := h.parser.FormatError(err.Error())
			h.writeResponse(conn, response)
			cancel()
			continue
		}

		if cmd.Type == command.QUIT {
			h.writeResponse(conn, h.parser.FormatOK())
			cancel()
			return 
		}
		response := h.commandHandler.ExecuteCommand(ctx, cmd)
		h.writeResponse(conn, response)
		
		cancel()
	}

	if err := scanner.Err(); err != nil {
		if isNormalDisconnect(err) {
			log.Printf("Client disconected: %v", conn.RemoteAddr())
		} else {
			log.Printf("Error reading %v: %v", conn.RemoteAddr(), err)
		}
	}
}

func isNormalDisconnect(err error) bool {
	return err != nil 
}

func (h *TCPHandler) writeResponse(conn net.Conn, response string) {
	conn.Write([]byte(response + "\n"))
}
