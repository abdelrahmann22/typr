package chat

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

type Client struct {
	hub      *Hub
	conn     net.Conn
	send     chan []byte
	username string
}

func NewClient(hub *Hub, conn net.Conn, username string) *Client {
	return &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		username: username,
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	
	scanner := bufio.NewScanner(c.conn)
	for scanner.Scan() {
		content := scanner.Bytes();
		contentCopy := make([]byte, len(content))
		copy(contentCopy, content)
		formattedContent := fmt.Sprintf("%s: %s", c.username, string(contentCopy))
		msg := &Message{
			sender: c,
			content: []byte(formattedContent),
		}
		c.hub.broadcast <- msg
	}

	if err := scanner.Err(); err != nil {
		log.Printf("error reading from %s: %v", c.username, err)
	}
}

func (c *Client) WritePump() {
	defer c.conn.Close()

	for message := range c.send {
		_, err := c.conn.Write(message)
		if err != nil {
			return
		}
		_, err = c.conn.Write([]byte("\n"))
		if err != nil {
			return
		}
	}
}
