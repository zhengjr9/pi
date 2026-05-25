// pi — AI Coding Agent 可视化游戏引擎 + WebSocket 服务器
// 核心：办公室格子地图 + 角色FSM + Canvas渲染 + Hook/终端适配器
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/websocket"
	"github.com/zhengjr9/pi/core"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3100"
	}

	state := core.NewOfficeState()
	hub := core.NewHub(state)

	go hub.Run()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("upgrade error: %v", err)
			return
		}
		hub.AddClient(conn)
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/index.html")
	})

	log.Printf("🚀 PI server running on :%s", port)
	log.Printf("   WebUI:  http://localhost:%s/", port)
	log.Printf("   WS:     ws://localhost:%s/ws", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}