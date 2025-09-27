package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

const MaxConnections = 10

type Client struct {
	conn net.Conn
	name string
}

type Server struct {
	listener   net.Listener
	clients    map[string]*Client
	clientsMtx sync.RWMutex
	history    *History
	broadcast  chan Message
	port       int
}

func NewServer(port int) *Server {
	return &Server{
		clients:   make(map[string]*Client),
		history:   NewHistory(),
		broadcast: make(chan Message, 100),
		port:      port,
	}
}

func (s *Server) Start() error {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return err
	}
	s.listener = l
	fmt.Printf("Server listening on port %d...\n", s.port)

	// Запускаем обработчик рассылки
	go s.handleBroadcast()

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}

		s.clientsMtx.Lock()
		if len(s.clients) >= MaxConnections {
			s.clientsMtx.Unlock()
			conn.Write([]byte("Server full. Try again later.\n"))
			conn.Close()
			continue
		}
		s.clientsMtx.Unlock()

		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	conn.Write([]byte("Enter your name: "))
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	client := &Client{conn: conn, name: name}

	// Добавляем клиента
	s.clientsMtx.Lock()
	s.clients[name] = client
	s.clientsMtx.Unlock()

	// Отправляем историю
	for _, msg := range s.history.GetAll() {
		conn.Write([]byte(msg.String() + "\n"))
	}

	// Сообщение о входе
	enterMsg := Message{Time: time.Now(), From: "Server", Content: name + " joined the chat"}
	s.history.Add(enterMsg)
	s.broadcast <- enterMsg

	// Читаем входящие сообщения
	for {
		text, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}

		msg := Message{Time: time.Now(), From: name, Content: text}
		s.history.Add(msg)
		s.broadcast <- msg
	}

	// Удаляем клиента при выходе
	s.clientsMtx.Lock()
	delete(s.clients, name)
	s.clientsMtx.Unlock()

	leaveMsg := Message{Time: time.Now(), From: "Server", Content: name + " left the chat"}
	s.history.Add(leaveMsg)
	s.broadcast <- leaveMsg
}

func (s *Server) handleBroadcast() {
	for msg := range s.broadcast {
		s.clientsMtx.RLock()
		for _, c := range s.clients {
			c.conn.Write([]byte(msg.String() + "\n"))
		}
		s.clientsMtx.RUnlock()
	}
}

func main() {
	server := NewServer(8080)
	if err := server.Start(); err != nil {
		fmt.Println("Error:", err)
	}
}
