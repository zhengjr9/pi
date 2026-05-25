// core/hub.go — WebSocket Hub：管理连接、广播消息
package core

import (
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

type Hub struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan []byte
	register  chan *websocket.Conn
	unregister chan *websocket.Conn
	state      *OfficeState
	mu         sync.RWMutex
}

func NewHub(state *OfficeState) *Hub {
	return &Hub{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
		state:      state,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case conn := <-h.register:
			h.mu.Lock()
			h.clients[conn] = true
			h.mu.Unlock()
			// 发送当前状态
			h.sendState(conn)
			log.Printf("client connected, total: %d", len(h.clients))

		case conn := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[conn]; ok {
				delete(h.clients, conn)
				conn.Close()
			}
			h.mu.Unlock()
			log.Printf("client disconnected, total: %d", len(h.clients))

		case msg := <-h.broadcast:
			h.mu.RLock()
			for conn := range h.clients {
				if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
					conn.Close()
					delete(h.clients, conn)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) Broadcast(msg []byte) {
	h.broadcast <- msg
}

func (h *Hub) AddClient(conn *websocket.Conn) {
	h.register <- conn
}

func (h *Hub) sendState(conn *websocket.Conn) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// 发送能力声明
	capMsg := ServerMessage{
		Type:    "providerCapabilities",
		Payload: ProviderCapabilities{SupportsHooks: true, Version: "1.0.0"},
	}
	conn.WriteJSON(capMsg)

	// 发送现有角色
	chars := make([]*Character, 0, len(h.state.Characters))
	for _, c := range h.state.Characters {
		chars = append(chars, c)
	}
	existingMsg := ServerMessage{Type: "existingAgents", Payload: chars}
	conn.WriteJSON(existingMsg)

	// 发送布局
	layoutMsg := ServerMessage{Type: "layoutLoaded", Payload: h.state.Layout}
	conn.WriteJSON(layoutMsg)
}