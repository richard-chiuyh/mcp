package config

import "github.com/zeromicro/go-zero/mcp"

type Config struct {
	McpConf mcp.McpConf
	DBConf  []DBConf
}

type DBConf struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	DataSource   string `json:"dataSource"`
	MaxIdleConns int    `json:"maxIdleConns"`
	MaxOpenConns int    `json:"maxOpenConns"`
	MaxLifeTime  int    `json:"maxLifeTime"`
}
