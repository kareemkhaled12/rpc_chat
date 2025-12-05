package main

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
	"sync"
	"time"
)

type Message struct {
	Sender string
	Body   string
	Time   time.Time
	System bool
}

type ClientInfo struct {
	ID   string
	Addr string
}

type JoinArgs struct {
	ID   string
	Addr string
}
type JoinReply struct {
	History []Message
}

type SendArgs struct {
	ID  string
	Msg string
}
type SendReply struct{}

type ChatServer struct {
	mu      sync.Mutex
	clients map[string]ClientInfo
	history []Message
}

func NewChatServer() *ChatServer {
	return &ChatServer{
		clients: make(map[string]ClientInfo),
		history: []Message{},
	}
}

func (cs *ChatServer) Join(args JoinArgs, reply *JoinReply) error {
	cs.mu.Lock()
	cs.clients[args.ID] = ClientInfo{ID: args.ID, Addr: args.Addr}
	cs.mu.Unlock()

	systemMsg := Message{
		Sender: "SYSTEM",
		Body:   fmt.Sprintf("User [%s] joined", args.ID),
		Time:   time.Now(),
		System: true,
	}

	cs.appendMessage(systemMsg)
	go cs.broadcast(systemMsg, args.ID)

	reply.History = cs.history
	return nil
}

func (cs *ChatServer) SendMessage(args SendArgs, reply *SendReply) error {
	msg := Message{
		Sender: args.ID,
		Body:   args.Msg,
		Time:   time.Now(),
		System: false,
	}

	cs.appendMessage(msg)
	go cs.broadcast(msg, args.ID)
	return nil
}

func (cs *ChatServer) appendMessage(m Message) {
	cs.mu.Lock()
	cs.history = append(cs.history, m)
	cs.mu.Unlock()
}

func (cs *ChatServer) broadcast(m Message, except string) {
	cs.mu.Lock()
	for id, info := range cs.clients {
		if id == except {
			continue
		}

		go func(addr string) {
			client, err := rpc.Dial("tcp", addr)
			if err != nil {
				return
			}
			var ack bool
			client.Call("ClientHandler.Receive", m, &ack)
			client.Close()
		}(info.Addr)
	}
	cs.mu.Unlock()
}

func main() {
	server := NewChatServer()
	rpcServer := rpc.NewServer()
	rpcServer.Register(server)

	l, err := net.Listen("tcp", ":5000")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Chat server running on port 5000...")

	for {
		conn, err := l.Accept()
		if err != nil {
			continue
		}
		go rpcServer.ServeConn(conn)
	}
}
