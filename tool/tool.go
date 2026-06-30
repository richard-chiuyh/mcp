package tool

import (
	"context"

	"github.com/zeromicro/go-zero/mcp"
)

type ToolIn struct {
	In string `json:"in" jsonschema:"输入字符串"`
}

type ToolOut struct {
	Out string `json:"out" jsonschema:"输出字符串"`
}

func RegisterTool(s mcp.McpServer) {
	tool := &mcp.Tool{
		Name:        "tool",
		Description: "工具实例",
	}
	mcp.AddTool(s, tool, func(ctx context.Context, req *mcp.CallToolRequest, args *ToolIn) (*mcp.CallToolResult, *ToolOut, error) {
		return nil, nil, nil
	})
}
