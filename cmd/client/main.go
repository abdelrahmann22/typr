package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func forwardStdinToServer(conn net.Conn, errCh chan<- error) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if _, err := conn.Write(append(scanner.Bytes(), '\n')); err != nil {
			errCh <- err
			return
		}
	}
	if err := scanner.Err(); err != nil {
		errCh <- err
		return
	}
	errCh <- nil
}

func forwardServerToStdout(conn net.Conn, errCh chan<- error) {
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		message := scanner.Bytes()
		fmt.Fprintf(os.Stdout, "%s\n", message)
	}
	if err := scanner.Err(); err != nil {
		errCh <- err
		return
	}
	errCh <- nil
}

func main() {
	var serverAddr string
	if len(os.Args) < 2 {
		serverAddr = "localhost:9000"
	} else {
		serverAddr = os.Args[1]
	}

	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		fmt.Printf("Connect error: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your username: ")
	username, err := reader.ReadString('\n')

	if err != nil {
		log.Printf("failed reading username: %v", err)
		return
	}

	if _, err := conn.Write([]byte(username)); err != nil {
		log.Printf("failed sending username: %v", err)
		return
	}

	errCh := make(chan error, 2)
	go forwardStdinToServer(conn, errCh)
	go forwardServerToStdout(conn, errCh)

	if err := <-errCh; err != nil {
		log.Printf("client stopped: %v", err)
	}
}
