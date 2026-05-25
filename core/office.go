// core/office.go — 办公室引擎：角色管理、寻路、状态更新
package core

import (
	"encoding/json"
	"math/rand"
)

type OfficeState struct {
	Layout         OfficeLayout            `json:"layout"`
	Characters     map[string]*Character   `json:"characters"`
	SelectedAgent  string                  `json:"selectedAgent,omitempty"`
	hub            *Hub                     `json:"-"`
}

func NewOfficeState() *OfficeState {
	state := &OfficeState{
		Characters: make(map[string]*Character),
	}
	state.Layout = newDefaultLayout()
	return state
}

func newDefaultLayout() OfficeLayout {
	width, height := 20, 15
	tiles := make([]FloorTile, 0, width*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			tiles = append(tiles, FloorTile{X: x, Y: y, Color: "#3a3a4a"})
		}
	}
	walls := make([][]bool, height)
	for i := range walls {
		walls[i] = make([]bool, width)
	}
	return OfficeLayout{
		Width:      width,
		Height:     height,
		FloorTiles: tiles,
		Walls:      walls,
		Furniture: make(map[string]struct {
			ID   string `json:"id"`
			X    int    `json:"x"`
			Y    int    `json:"y"`
			Type string `json:"type"`
		}),
		Seats: make(map[string]struct {
			ID string `json:"id"`
			X  int    `json:"x"`
			Y  int    `json:"y"`
		}),
	}
}

func (s *OfficeState) SetHub(hub *Hub) {
	s.hub = hub
}

// CreateAgent 添加新角色
func (s *OfficeState) CreateAgent(id, name, sessionID string) *Character {
	char := &Character{
		ID:       id,
		Name:     name,
		X:        1 + rand.Intn(s.Layout.Width-2),
		Y:        1 + rand.Intn(s.Layout.Height-2),
		Status:   StatusIdle,
	}
	s.Characters[id] = char
	s.broadcast("agentCreated", AgentCreated{AgentID: id, Name: name, SessionID: sessionID})
	return char
}

// CloseAgent 移除角色
func (s *OfficeState) CloseAgent(id string) {
	if _, ok := s.Characters[id]; ok {
		delete(s.Characters, id)
		s.broadcast("agentClosed", AgentClosed{AgentID: id})
	}
}

// UpdateStatus 更新角色状态
func (s *OfficeState) UpdateStatus(id string, status AgentStatus, toolName string) {
	if char, ok := s.Characters[id]; ok {
		char.Status = status
		s.broadcast("agentStatus", AgentStatusUpdate{
			AgentID:  id,
			Status:   status,
			ToolName: toolName,
		})
	}
}

// BFS 寻路
func (s *OfficeState) BFS(fromX, fromY, toX, toY int) bool {
	if toX < 0 || toX >= s.Layout.Width || toY < 0 || toY >= s.Layout.Height {
		return false
	}
	if s.Layout.Walls[toY][toX] {
		return false
	}
	// 简化BFS
	visited := make(map[string]bool)
	queue := [][2]int{{fromX, fromY}}
	visited[formatPos(fromX, fromY)] = true

	dirs := [][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if curr[0] == toX && curr[1] == toY {
			return true
		}
		for _, d := range dirs {
			nx, ny := curr[0]+d[0], curr[1]+d[1]
			key := formatPos(nx, ny)
			if nx >= 0 && nx < s.Layout.Width && ny >= 0 && ny < s.Layout.Height &&
				!visited[key] && !s.Layout.Walls[ny][nx] {
				visited[key] = true
				queue = append(queue, [2]int{nx, ny})
			}
		}
	}
	return false
}

// MoveTo 移动角色到目标格子
func (s *OfficeState) MoveTo(id string, toX, toY int) {
	if char, ok := s.Characters[id]; ok {
		if s.BFS(char.X, char.Y, toX, toY) {
			char.X = toX
			char.Y = toY
		}
	}
}

func (s *OfficeState) broadcast(typ string, payload interface{}) {
	if s.hub == nil {
		return
	}
	msg := ServerMessage{Type: typ, Payload: payload}
	data, _ := json.Marshal(msg)
	s.hub.Broadcast(data)
}

func formatPos(x, y int) string {
	return string(rune('0'+x)) + "," + string(rune('0'+y))
}