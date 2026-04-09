package main

import "github.com/abdelrahmann22/typr/internal/chat"

func main() {
	server := chat.NewServer(":9000")
	server.Run()
}
