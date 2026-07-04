package tool

import (
	"mcp/svc"

	"github.com/zeromicro/go-zero/mcp"
)

func RegisterTool(s mcp.McpServer, svc *svc.ServiceContext) {
	registerQueryTool(s, svc)
	registerListTool(s, svc)
}
