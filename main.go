package main

import (
	"mcp/config"
	"mcp/tool"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/mcp"
)

func main() {
	var c config.Config
	conf.MustLoad("etc/config.yaml", &c)

	logx.DisableStat()

	server := mcp.NewMcpServer(c.Mcp)
	tool.RegisterTool(server)
	defer server.Stop()
	server.Start()
}
