package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	room := NewRoom()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket upgrade failed: %v", err)
			return
		}

		// 每个连接都在自己的 goroutine 里处理
		go room.HandleNewConnection(conn)
	})

	addr := ":3000"
	fmt.Printf("斗地主服务器已启动，监听 %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
