package main

import (
	"fmt"
	"log"
	"net"
	"time"

	"github.com/hashicorp/yamux"
)

func runServer(listener net.Listener) {
	fmt.Println("Server started  on", listener.Addr())

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}

		session, err := yamux.Server(conn, nil)
		if err != nil {
			log.Printf("yamux server error: %v", err)
			continue
		}

		//
		go func() {
			for {
				stream, err := session.Accept()
				if err != nil {
					log.Printf("accept stream error: %v", err)
					return
				}

				go func(s net.Conn) {
					defer s.Close()
					buf := make([]byte, 1024)
					n, _ := s.Read(buf)
					msg := string(buf[:n])
					log.Printf("Server received: %s", msg)
					s.Write([]byte("pong: " + msg))
				}(stream)
			}
		}()
	}
}

func runClient() {
	time.Sleep(time.Second) // Wait for server to start

	conn, err := net.Dial("tcp", "127.0.0.1:9999")
	if err != nil {
		log.Fatalf("dial error: %v", err)
	}

	session, err := yamux.Client(conn, nil)
	if err != nil {
		log.Fatalf("yamux client error: %v", err)
	}

	for i := 0; i < 3; i++ {
		stream, err := session.Open()
		if err != nil {
			log.Fatalf("open stream error: %v", err)
		}

		msg := fmt.Sprintf("ping-%d", i)
		stream.Write([]byte(msg))

		buf := make([]byte, 1024)
		n, _ := stream.Read(buf)
		fmt.Printf("Client got: %s\n", string(buf[:n]))

		stream.Close()
	}
}

func main() {
	ln, err := net.Listen("tcp", ":9999")
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}

	go runServer(ln)
	runClient()

	// Block forever
	select {}
}
