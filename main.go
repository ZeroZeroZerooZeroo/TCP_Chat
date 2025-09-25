package main

import (
	"log"
	"net"
)

func main() {
	s := newServer()
	go s.run()

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Unable to start the server: %s", err.Error())
	}

	defer listener.Close()

	log.Printf("Server is running on port :8080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to connect: %s", err.Error())
			continue
		}
		go s.newClient(conn)
	}
}
