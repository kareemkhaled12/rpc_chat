package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/rpc"
	"os"
	"strings"
	"time"
)

type Message struct {
	Sender string
	Body   string
	Time   time.Time
	System bool
}

type SendArgs struct {
	ID  string
	Msg string
}
type SendReply struct{}

type JoinArgs struct {
	ID   string
	Addr string
}
type JoinReply struct {
	History []Message
}

type ClientHandler struct {
	ID string
}

func (c *ClientHandler) Receive(m Message, ack *bool) error {
	*ack = true

	timestamp := m.Time.Format("15:04:05")

	if m.System {
		fmt.Printf("[SYSTEM %s] %s\n", timestamp, m.Body)
	} else {
		fmt.Printf("[%s %s] %s\n", m.Sender, timestamp, m.Body)
	}
	return nil
}

func startCallback(id, addr string) {
	s := rpc.NewServer()
	s.Register(&ClientHandler{ID: id})

	l, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("callback listen error: %v", err)
	}

	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				continue
			}
			go s.ServeConn(conn)
		}
	}()
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run client.go <id> <port>")
		return
	}

	id := os.Args[1]
	port := os.Args[2]
	callbackAddr := "localhost:" + port

	startCallback(id, callbackAddr)

	server, err := rpc.Dial("tcp", "localhost:5000")
	if err != nil {
		log.Fatalf("dial error: %v", err)
	}
	defer server.Close()

	var joinReply JoinReply
	err = server.Call("ChatServer.Join", JoinArgs{ID: id, Addr: callbackAddr}, &joinReply)
	if err != nil {
		log.Fatalf("join error: %v", err)
	}

	fmt.Println("----- Chat History -----")
	for _, m := range joinReply.History {
		t := m.Time.Format("15:04:05")
		if m.System {
			fmt.Printf("[SYSTEM %s] %s\n", t, m.Body)
		} else {
			fmt.Printf("[%s %s] %s\n", m.Sender, t, m.Body)
		}
	}
	fmt.Println("------------------------")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		txt := strings.TrimSpace(scanner.Text())

		if txt == "" {
			continue
		}
		if txt == "/exit" {
			fmt.Println("Exiting...")
			return
		}

		var sendReply SendReply
		err = server.Call("ChatServer.SendMessage", SendArgs{ID: id, Msg: txt}, &sendReply)
		if err != nil {
			fmt.Println("Send error:", err)
		} else {
			fmt.Printf("[you %s] %s\n", time.Now().Format("15:04:05"), txt)
		}
	}
}
