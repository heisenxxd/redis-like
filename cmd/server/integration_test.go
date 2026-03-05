package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"redis-like/internal/container"
	"redis-like/internal/persistence"
	"strconv"
	"strings"
	"testing"
	"time"
)

func startTestServer(t *testing.T, enableAOF bool) (string, func()) {
	t.Helper()

	if enableAOF {
		_ = os.Remove("test_data.aof")
	}

	opt := persistence.AOFProviderOption{
		EnableAOF: enableAOF,
		FilePath:  "test_data.aof",
	}
	ctn, cleanup, err := container.InitializeContainer(opt)
	if err != nil {
		t.Fatalf("Failed to create container: %v", err)
	}

	if enableAOF && ctn.Persistence != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := ctn.Persistence.Replay(ctx, ctn.Storage); err != nil {
			t.Logf("AOF replay warning: %v", err)
		}
	}

	ctn.Storage.StartCleanup(1000)

	serverListener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("Failed to listen: %v", err)
	}
	addr := serverListener.Addr().String()

	serverDone := make(chan struct{})

	go func() {
		defer close(serverDone)
		for {
			conn, err := serverListener.Accept()
			if err != nil {
				return
			}
			go ctn.TCPHandler.HandleConnection(conn)
		}
	}()

	testCleanup := func() {
		_ = serverListener.Close()
		<-serverDone
		ctn.Storage.StopCleanup()
		if cleanup != nil {
			cleanup()
		}
		_ = ctn.Close()
		if enableAOF {
			_ = os.Remove("test_data.aof")
		}
	}

	return addr, testCleanup
}

func sendCommand(t *testing.T, conn net.Conn, cmd string) string {
	_, err := fmt.Fprintf(conn, "%s\n", cmd)
	if err != nil {
		t.Fatalf("Failed to send command: %v", err)
	}

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		t.Fatalf("Failed to read response")
	}
	return strings.TrimSpace(scanner.Text())
}

func TestServerSETGET(t *testing.T) {
	addr, cleanup := startTestServer(t, false)
	defer cleanup()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	response := sendCommand(t, conn, "SET key1 value1")
	if response != "OK" {
		t.Errorf("Expected OK, got %s", response)
	}

	response = sendCommand(t, conn, "GET key1")
	if response != "value1" {
		t.Errorf("Expected 'value1', got '%s'", response)
	}

	response = sendCommand(t, conn, "GET nonexistent")
	if response != "nil" {
		t.Errorf("Expected 'nil', got '%s'", response)
	}
}

func TestServerDEL(t *testing.T) {
	addr, cleanup := startTestServer(t, false)
	defer cleanup()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	sendCommand(t, conn, "SET key1 value1")
	sendCommand(t, conn, "SET key2 value2")

	response := sendCommand(t, conn, "DEL key1")
	if response != "1" {
		t.Errorf("Expected '1', got %s", response)
	}

	response = sendCommand(t, conn, "GET key1")
	if response != "nil" {
		t.Errorf("Expected 'nil', got '%s'", response)
	}

	response = sendCommand(t, conn, "DEL nonexistent")
	if response != "0" {
		t.Errorf("Expected '0', got %s", response)
	}
}

func TestServerEXPIRE(t *testing.T) {
	addr, cleanup := startTestServer(t, false)
	defer cleanup()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	sendCommand(t, conn, "SET key1 value1")

	response := sendCommand(t, conn, "EXPIRE key1 1")
	if response != "OK" {
		t.Errorf("Expected 'OK', got %s", response)
	}

	response = sendCommand(t, conn, "TTL key1")
	ttl, err := strconv.Atoi(response)
	if err != nil || ttl < 0 || ttl > 1 {
		t.Errorf("Expected TTL between 0 and 1, got %s", response)
	}

	time.Sleep(1200 * time.Millisecond)

	response = sendCommand(t, conn, "GET key1")
	if response != "nil" {
		t.Errorf("Expected 'nil' for expired key, got %s", response)
	}
}

func TestServerPERSIST(t *testing.T) {
	addr, cleanup := startTestServer(t, false)
	defer cleanup()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	sendCommand(t, conn, "SET key1 value1")
	sendCommand(t, conn, "EXPIRE key1 60")

	response := sendCommand(t, conn, "PERSIST key1")
	if response != "OK" {
		t.Errorf("Expected 'OK', got %s", response)
	}

	response = sendCommand(t, conn, "TTL key1")
	if response != "-1" {
		t.Errorf("Expected '-1', got %s", response)
	}
}

func TestServerAOF(t *testing.T) {
	addr, cleanup := startTestServer(t, true)
	defer cleanup()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	sendCommand(t, conn, "SET key1 value1")
	sendCommand(t, conn, "SET key2 value2")
	sendCommand(t, conn, "EXPIRE key1 60")
	conn.Close()

	ctx := context.Background()
	opt := persistence.AOFProviderOption{
		EnableAOF: true,
		FilePath:  "test_data.aof",
	}
	ctn, cleanup, err := container.InitializeContainer(opt)
	if err != nil {
		t.Fatalf("Failed to create container: %v", err)
	}
	defer func() {
		if cleanup != nil {
			cleanup()
		}
		ctn.Close()
	}()

	if err := ctn.Persistence.Replay(ctx, ctn.Storage); err != nil {
		t.Fatalf("Failed to replay AOF: %v", err)
	}

	val, found := ctn.Storage.Get(ctx, "key1")
	if !found {
		t.Error("key1 should exist after AOF replay")
	}
	if val != "value1" {
		t.Errorf("Expected 'value1', got '%s'", val)
	}

	val, found = ctn.Storage.Get(ctx, "key2")
	if !found {
		t.Error("key2 should exist after AOF replay")
	}
	if val != "value2" {
		t.Errorf("Expected 'value2', got '%s'", val)
	}
}

func TestServerInvalidCommand(t *testing.T) {
	addr, cleanup := startTestServer(t, false)
	defer cleanup()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	response := sendCommand(t, conn, "INVALID command")
	if !strings.HasPrefix(response, "ERR") {
		t.Errorf("Expected error response, got '%s'", response)
	}
}

func TestServerKEYS(t *testing.T) {
	addr, cleanup := startTestServer(t, false)
	defer cleanup()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	sendCommand(t, conn, "SET user:1 name1")
	sendCommand(t, conn, "SET user:2 name2")
	sendCommand(t, conn, "SET product:1 item1")

	response := sendCommand(t, conn, "KEYS *")
	keys := strings.Fields(response)
	if len(keys) < 3 {
		t.Errorf("Expected at least 3 keys, got %d", len(keys))
	}

	response = sendCommand(t, conn, "KEYS user:*")
	keys = strings.Fields(response)
	if len(keys) != 2 {
		t.Errorf("Expected 2 keys matching user:*, got %d", len(keys))
	}
}

func TestServerEXISTS(t *testing.T) {
	addr, cleanup := startTestServer(t, false)
	defer cleanup()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	sendCommand(t, conn, "SET key1 value1")

	response := sendCommand(t, conn, "EXISTS key1")
	if response != "1" {
		t.Errorf("Expected '1', got '%s'", response)
	}

	response = sendCommand(t, conn, "EXISTS nonexistent")
	if response != "0" {
		t.Errorf("Expected '0', got '%s'", response)
	}

	response = sendCommand(t, conn, "EXISTS key1 nonexistent")
	if response != "1" {
		t.Errorf("Expected '1' (one exists), got '%s'", response)
	}
}

func TestServerPING(t *testing.T) {
	addr, cleanup := startTestServer(t, false)
	defer cleanup()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	response := sendCommand(t, conn, "PING")
	if response != "PONG" {
		t.Errorf("Expected 'PONG', got '%s'", response)
	}

	response = sendCommand(t, conn, "PING hello")
	if response != "hello" {
		t.Errorf("Expected 'hello', got '%s'", response)
	}
}

func TestServerINFO(t *testing.T) {
	addr, cleanup := startTestServer(t, false)
	defer cleanup()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	sendCommand(t, conn, "SET key1 value1")
	sendCommand(t, conn, "GET key1")
	sendCommand(t, conn, "PING")

	_, err = fmt.Fprintf(conn, "INFO\n")
	if err != nil {
		t.Fatalf("Failed to send command: %v", err)
	}

	scanner := bufio.NewScanner(conn)
	var response strings.Builder
	firstLine := true
	for scanner.Scan() {
		line := scanner.Text()
		if firstLine {
			response.WriteString(line)
			firstLine = false
		} else {
			response.WriteString("\n")
			response.WriteString(line)
		}
		if strings.Contains(line, "db0:keys=") {
			break
		}
		if response.Len() > 1000 {
			break
		}
	}
	infoResponse := response.String()

	if !strings.Contains(infoResponse, "redis_version") {
		t.Errorf("INFO should contain redis_version, got: %s", infoResponse[:min(300, len(infoResponse))])
	}
	if !strings.Contains(infoResponse, "uptime_in_seconds") {
		t.Errorf("INFO should contain uptime_in_seconds, got: %s", infoResponse[:min(300, len(infoResponse))])
	}
	if !strings.Contains(infoResponse, "total_commands_processed") {
		t.Errorf("INFO should contain total_commands_processed, got: %s", infoResponse[:min(300, len(infoResponse))])
	}
	if !strings.Contains(infoResponse, "db0:keys=") {
		t.Errorf("INFO should contain keyspace info, got: %s", infoResponse[:min(300, len(infoResponse))])
	}
}
