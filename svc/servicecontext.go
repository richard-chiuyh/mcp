package svc

import (
	"mcp/client"
	"mcp/config"

	"gorm.io/gorm"
)

type ServiceContext struct {
	conf config.Config
	src  map[string]*gorm.DB
}

func NewServiceContext(c config.Config) (*ServiceContext, error) {
	src, err := client.NewSrc(c.DBConf)
	if err != nil {
		return nil, err
	}
	return &ServiceContext{
		conf: c,
		src:  src,
	}, nil
}

func (s *ServiceContext) GetDB(name string) (*gorm.DB, bool) {
	db, ok := s.src[name]
	return db, ok
}

func (s *ServiceContext) ListDBConns() map[string]string {
	dbConns := make(map[string]string, len(s.conf.DBConf))
	for _, db := range s.conf.DBConf {
		dbConns[db.Name] = db.Description
	}
	return dbConns
}
