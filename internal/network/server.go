package network

import (
	"fmt"
	"log"
	"net"
)

// Server represents a network server
type Server struct {
	address string
	handler *Handler
}

// NewServer creates a new server instance
func NewServer(address string, handler *Handler) *Server {
	return &Server{
		address: address,
		handler: handler,
	}
}

// Start starts the server
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf("failed to start server: %v", err)
	}
	defer listener.Close()

	log.Printf("Server started on %s", s.address)
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		go s.handleConnection(conn)
	}
}

// handleConnection handles an incoming connection
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	buffer := make([]byte, 1024)
	for {
		n, err := conn.Read(buffer)
		if err != nil {
			log.Printf("Error reading from connection: %v", err)
			return
		}

		msg := Message{
			Type:    "transaction", // Example: parse the message type
			Payload: string(buffer[:n]),
		}
		s.handler.HandleMessage(msg)
	}
}