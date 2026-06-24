package router

import (
	"context"
	"net/http"

	"github.com/ao9911/go-gin-gorm/conf"
	"github.com/ao9911/go-gin-gorm/pkg/transport/httpserver"
	"github.com/ao9911/go-gin-gorm/service"
	"github.com/gin-gonic/gin"
)

var srv *service.Service

func startHttp(c *conf.Config) {
	srv = service.New(c)
	r := gin.New()
	r.UseH2C = true
	r.Use(gin.Recovery())
	r.GET("/health", health)

	v1 := r.Group("/api/v1")
	v1.POST("/signup", SignUp)
	v1.POST("/login", Login)

	c.HttpServer.Handler = r
	httpserver.Run(c.HttpServer)
}

func stopHttp(ctx context.Context) {
	httpserver.Stop(ctx)
	srv.Close()
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
