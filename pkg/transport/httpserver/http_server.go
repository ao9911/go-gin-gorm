package httpserver

import (
	"context"
	"net/http"
	"time"

	"github.com/ao9911/go-gin-gorm/pkg/log"
)

type Config struct {
	Addr         string        `ini:"addr"`
	Handler      http.Handler  `ini:"-"`
	ReadTimeout  time.Duration `ini:"readTimeout"`
	WriteTimeout time.Duration `ini:"writeTimeout"`
}

var httpServer *http.Server

func Run(c *Config) {
	httpServer = &http.Server{
		Addr:         c.Addr,
		Handler:      c.Handler,
		ReadTimeout:  c.ReadTimeout,
		WriteTimeout: c.WriteTimeout,
	}

	go func() {
		log.Infof("http server succeed listening at %v", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
}

func Stop(ctx context.Context) {
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Errorf("http server stop error %v", err)
	}
}
