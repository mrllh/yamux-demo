package main

import (
	"fmt"
	"log"
	"net"
	"time"

	"github.com/hashicorp/yamux"
)

func main() {
	// 连接服务器
	conn, err := net.Dial("tcp", "127.0.0.1:9999")
	if err != nil {
		log.Fatalf("dial error: %v", err)
	}
	defer conn.Close()

	// 创建客户端 session
	session, err := yamux.Client(conn, nil)
	if err != nil {
		log.Fatalf("create session error: %v", err)
	}

	// 启动 3 个并发 stream
	for i := 0; i < 3; i++ {
		go func(id int) {
			stream, err := session.Open()
			if err != nil {
				log.Printf("[client-stream %d] open error: %v", id, err)
				return
			}
			defer stream.Close()

			for j := 0; j < 3; j++ { // 每个 stream 发 3 条消息
				msg := fmt.Sprintf("stream-%d: ping-%d", id, j)
				_, err := stream.Write([]byte(msg))
				if err != nil {
					log.Printf("[client-stream %d] write error: %v", id, err)
					return
				}

				// 接收回应
				buf := make([]byte, 1024)
				n, err := stream.Read(buf)
				if err != nil {
					log.Printf("[client-stream %d] read error: %v", id, err)
					return
				}
				log.Printf("[client-stream %d] got from server: %s", id, string(buf[:n]))

				time.Sleep(300 * time.Millisecond) // 加延时，方便观察交错
			}
		}(i + 1) // ID 从 1 开始，方便和 server 对比
	}

	// 阻塞，防止 main 提前退出
	select {}
}
