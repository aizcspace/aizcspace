package cli

import "errors"

var (
	ErrNoAvailableTool = errors.New("no available tool")
	ErrToolNotFound    = errors.New("tool not found")
	ErrAuthFailed      = errors.New("authentication failed")
)

// Request 扩展请求
type Request struct {
	Prompt        string
	Model         string
	User          string
	PreferredTool string
}
