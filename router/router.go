package router

import (
	"context"

	"github.com/ao9911/go-gin-gorm/conf"
)

func Init(c *conf.Config) {
	startHttp(c)
}

func Stop(ctx context.Context) {
	stopHttp(ctx)
}
