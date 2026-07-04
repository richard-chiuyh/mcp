package client

import (
	"fmt"
	"mcp/config"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func NewSrc(dbConf []config.DBConf) (map[string]*gorm.DB, error) {
	if len(dbConf) == 0 {
		return nil, fmt.Errorf("no database configuration provided")
	}

	src := make(map[string]*gorm.DB, len(dbConf))
	for _, conf := range dbConf {
		conn, err := gorm.Open(mysql.Open(conf.DataSource), &gorm.Config{})
		if err != nil {
			return nil, fmt.Errorf("failed to connect to database %s: %v", conf.Name, err)
		}
		db, err := conn.DB()
		if err != nil {
			return nil, fmt.Errorf("failed to get database instance for %s: %v", conf.Name, err)
		}
		if db.Ping() != nil {
			return nil, fmt.Errorf("failed to ping database %s: %v", conf.Name, err)
		}
		if conf.MaxIdleConns > 0 {
			db.SetMaxIdleConns(conf.MaxIdleConns)
		}
		if conf.MaxOpenConns > 0 {
			db.SetMaxOpenConns(conf.MaxOpenConns)
		}
		if conf.MaxLifeTime > 0 {
			db.SetConnMaxLifetime(time.Duration(conf.MaxLifeTime) * time.Second)
		}
		src[conf.Name] = conn
	}

	return src, nil
}
