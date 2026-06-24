package dao

import (
	"github.com/ao9911/go-gin-gorm/conf"
	igorm "github.com/ao9911/go-gin-gorm/pkg/database/gorm"

	"gorm.io/gorm"
)

type Dao struct {
	mysql *gorm.DB
}

func New(c *conf.Config) (d *Dao) {
	d = &Dao{
		mysql: igorm.NewORM(c.Mysql),
	}

	InitTables(d.mysql)
	return
}
