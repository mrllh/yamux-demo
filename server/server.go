package main

import (
	"fmt"
	"io"
	"log"
	"net"

	"github.com/hashicorp/yamux"
)

func main() {
	// 监听端口
	l, err := net.Listen("tcp", ":9999")
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}
	log.Println("Server started on", l.Addr())

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}

		// 创建 yamux session
		session, err := yamux.Server(conn, nil)
		if err != nil {
			log.Printf("create session error: %v", err)
			continue
		}

		// 并发处理多个流
		go handleSession(session)
	}
}

func handleSession(session *yamux.Session) {
	streamID := 0
	for {
		stream, err := session.Accept()
		if err != nil {
			log.Printf("accept stream error: %v", err)
			return
		}
		streamID++
		go handleStream(streamID, stream)
	}
}

func handleStream(id int, stream net.Conn) {
	defer stream.Close()
	buf := make([]byte, 1024)

	for {
		n, err := stream.Read(buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("[stream %d] read error: %v", id, err)
			}
			return
		}
		msg := string(buf[:n])
		log.Printf("[stream %d] Server received: %s", id, msg)

		resp := fmt.Sprintf("pong: %s", msg)
		_, err = stream.Write([]byte(resp))
		if err != nil {
			log.Printf("[stream %d] write error: %v", id, err)
			return
		}
	}
}
