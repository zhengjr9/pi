// core/types.go — 核心类型定义
package core

// AgentStatus 智能体状态
type AgentStatus string

const (
	StatusIdle       AgentStatus = "idle"
	StatusTyping     AgentStatus = "typing"
	StatusReading    AgentStatus = "reading"
	StatusRunning    AgentStatus = "running"
	StatusWaiting    AgentStatus = "waiting"
	StatusPermission AgentStatus = "permission"
)

// Character 办公室角色
type Character struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Status   AgentStatus `json:"status"`
	SeatID   string `json:"seatId,omitempty"`
	ParentID string `json:"parentId,omitempty"` // sub-agent 绑定父级
}

// FloorTile 地板格子
type FloorTile struct {
	X     int    `json:"x"`
	Y     int    `json:"y"`
	Color string `json:"color"`
}

// OfficeLayout 办公室布局
type OfficeLayout struct {
	Width      int          `json:"width"`
	Height     int          `json:"height"`
	FloorTiles []FloorTile  `json:"floorTiles"`
	Walls      [][]bool     `json:"walls"`      // 2D bool grid
	Furniture map[string]struct {
		ID   string `json:"id"`
		X    int    `json:"x"`
		Y    int    `json:"y"`
		Type string `json:"type"`
	} `json:"furniture"`
	Seats map[string]struct {
		ID   string `json:"id"`
		X    int    `json:"x"`
		Y    int    `json:"y"`
	} `json:"seats"`
}

// ServerMessage 服务端→客户端消息
type ServerMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload,omitempty"`
}

// ClientMessage 客户端→服务端消息
type ClientMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload,omitempty"`
}

// AgentCreated 智能体创建事件
type AgentCreated struct {
	AgentID   string `json:"agentId"`
	Name      string `json:"name"`
	SessionID string `json:"sessionId"`
}

// AgentClosed 智能体关闭事件
type AgentClosed struct {
	AgentID string `json:"agentId"`
}

// AgentStatus 智能体状态更新
type AgentStatusUpdate struct {
	AgentID string      `json:"agentId"`
	Status AgentStatus `json:"status"`
	ToolName string   `json:"toolName,omitempty"`
}

// AgentToolStart 工具开始执行
type AgentToolStart struct {
	AgentID  string `json:"agentId"`
	ToolName string `json:"toolName"`
}

// AgentToolDone 工具执行完成
type AgentToolDone struct {
	AgentID  string `json:"agentId"`
	ToolName string `json:"toolName"`
}

// ProviderCapabilities 服务端能力声明
type ProviderCapabilities struct {
	SupportsHooks bool `json:"supportsHooks"`
	Version       string `json:"version"`
}

