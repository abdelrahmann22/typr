package chat

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

type Server struct {
	hub      *Hub
	listener net.Listener
}

func NewServer(address string) *Server {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal("Error listening: ", err)
	}

	hub := NewHub()
	return &Server{
		hub:      hub,
		listener: listener,
	}
}

func (s *Server) Run() {
	defer s.listener.Close()
	fmt.Println("Server running on :9000")
	go s.hub.Run()

	for {
		conn, err := s.listener.Accept()

		if err != nil {
			log.Println("Error accepting connection: ", err)
			continue
		}

		go func(c net.Conn) {
			reader := bufio.NewReader(c)

			username, err := reader.ReadString('\n')
			
			if err != nil{
				c.Write([]byte("Error with handling the username"))
				c.Close()
				return
			}
			
			if username == "" {
				c.Write([]byte("Username cannot be empty. Disconnecting.\n"))
				c.Close()
				return
			}

			username = strings.TrimSpace(username)
			
			client := NewClient(s.hub, c, username)
			s.hub.register <- client
			go client.ReadPump()
			go client.WritePump()

		}(conn)

	}
}
