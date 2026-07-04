package tool

import (
	"context"
	"encoding/json"
	"mcp/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/mcp"
)

type ListIn struct{}

type ListOut struct {
	Tools map[string]string `json:"tools" jsonschema:"所有可用的数据库连接以及其描述"`
}

func registerListTool(s mcp.McpServer, svc *svc.ServiceContext) {
	tool := &mcp.Tool{
		Name:        "list",
		Description: "列出所有可用的数据库连接以及其描述",
	}
	mcp.AddTool(s, tool,
		func(ctx context.Context, req *mcp.CallToolRequest, args *ListIn) (*mcp.CallToolResult, *ListOut, error) {
			dbConns := svc.ListDBConns()
			callToolResult := &mcp.CallToolResult{}
			tools, err := json.Marshal(dbConns)
			if err != nil {
				callToolResult.SetError(err)
				logx.Errorf("failed to marshal tools: %v", err)
				return callToolResult, nil, err
			}
			callToolResult.UnmarshalJSON(tools)
			return callToolResult, &ListOut{Tools: dbConns}, nil
		})
}
