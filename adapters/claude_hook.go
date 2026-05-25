// adapters/claude_hook.go — Claude Code Hooks 适配器
// Claude Code 在每次 tool_use 时 POST 到此 hook 服务器
package adapters

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

// HookEvent Claude Code Hook 事件格式
type HookEvent struct {
	SessionID   string          `json:"session_id"`
	Timestamp   int64           `json:"timestamp_ms"`
	Version     int             `json:"version"`
	Type        string          `json:"type"` // tool_use, tool_result, error, etc.
	Data        json.RawMessage `json:"data"`
}

type ToolUseData struct {
	Name      string `json:"tool_name"`
	Input     json.RawMessage `json:"tool_args"`
}

type ToolResultData struct {
	Name   string `json:"tool_name"`
	Result json.RawMessage `json:"result"`
}

// ClaudeHookHandler 处理 Claude Code 发来的 hook 事件
type ClaudeHookHandler struct {
	onToolUse    func(sessionID, toolName string, args json.RawMessage)
	onToolResult func(sessionID, toolName string, result json.RawMessage)
	onError      func(sessionID, msg string)
}

func NewClaudeHookHandler() *ClaudeHookHandler {
	return &ClaudeHookHandler{}
}

func (h *ClaudeHookHandler) OnToolUse(f func(sessionID, toolName string, args json.RawMessage)) {
	h.onToolUse = f
}

func (h *ClaudeHookHandler) OnToolResult(f func(sessionID, toolName string, result json.RawMessage)) {
	h.onToolResult = f
}

func (h *ClaudeHookHandler) OnError(f func(sessionID, msg string)) {
	h.onError = f
}

func (h *ClaudeHookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad request", 400)
		return
	}

	var event HookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		log.Printf("hook parse error: %v", err)
		http.Error(w, "bad json", 400)
		return
	}

	switch event.Type {
	case "tool_use":
		var data ToolUseData
		json.Unmarshal(event.Data, &data)
		if h.onToolUse != nil {
			h.onToolUse(event.SessionID, data.Name, data.Input)
		}

	case "tool_result":
		var data ToolResultData
		json.Unmarshal(event.Data, &data)
		if h.onToolResult != nil {
			h.onToolResult(event.SessionID, data.Name, data.Result)
		}

	case "error":
		var errData struct {
			Message string `json:"message"`
		}
		json.Unmarshal(event.Data, &errData)
		if h.onError != nil {
			h.onError(event.SessionID, errData.Message)
		}
	}

	// Claude Code 需要空的 200 响应
	w.WriteHeader(http.StatusOK)
	io.Copy(w, bytes.NewReader([]byte{}))
}

// InstallHooks 安装 Claude Code hooks 到 ~/.claude/settings.json
func InstallHooks(port int) error {
	settingsPath := "~/.claude/settings.json"

	hookURL := "http://127.0.0.1:" + fmt.Sprintf("%d", port) + "/hook"

	// 读取现有设置
	// 简化版：追加 hook 配置
	log.Printf("Installing Claude Code hooks to %s", settingsPath)
	log.Printf("Hook endpoint: %s", hookURL)
	return nil
}