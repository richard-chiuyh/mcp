package main

import (
	"mcp/config"
	"mcp/svc"
	"mcp/tool"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/mcp"
)

func main() {
	var c config.Config
	conf.MustLoad("etc/config.yaml", &c)

	logx.DisableStat()

	svc, err := svc.NewServiceContext(c)
	if err != nil {
		logx.Errorf("failed to create service context: %v", err)
		return
	}

	server := mcp.NewMcpServer(c.McpConf)
	tool.RegisterTool(server, svc)

	defer server.Stop()
	server.Start()
}
