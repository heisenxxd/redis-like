package main

import (
	"context"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"redis-like/internal/container"
	"redis-like/internal/persistence"
	"syscall"
	"time"
)

var (
	port      = flag.String("port", "6379", "port to listen on")
	enableAOF = flag.Bool("aof", false, "Enable append-only file persistence")
	aofFile   = flag.String("aof-file", "data.aof", "Path to append-only file")
)

func main() {
	flag.Parse()

	opt := persistence.AOFProviderOption{
		EnableAOF: *enableAOF,
		FilePath:  *aofFile,
	}
	container, cleanup, err := container.InitializeContainer(opt)
	if err != nil {
		log.Fatalf("Error inicializing container: %v", err)
	}

	defer func() {
		if cleanup != nil {
			cleanup()
		}
		container.Close()
	}()

	if *enableAOF && container.Persistence != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := container.Persistence.Replay(ctx, container.Storage); err != nil {
			log.Printf("Warning: failed to replay AOF: %v", err)
		} else {
			log.Printf("Replayed AOF")
		}
	}
	container.Storage.StartCleanup(1000)
	defer container.Storage.StopCleanup()
	listener, err := net.Listen("tcp", ":"+*port)
	if err != nil {
		log.Fatalf("Error listening on port %v: %v", *port, err)
	}
	defer listener.Close()

	log.Printf("Server listening on port %v. (AOF: %v)", *port, *enableAOF)

	signChan := make(chan os.Signal, 1)
	signal.Notify(signChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signChan
		log.Printf("SignalTerm received, shutting down")
		listener.Close()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-signChan:
				log.Printf("Listener closed for shutdown")
				return
			default:
				log.Printf("Error accepting connection: %v", err)
				continue
			}
		}
		go container.TCPHandler.HandleConnection(conn)
	}
}
