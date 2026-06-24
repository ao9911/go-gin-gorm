package redis

import (
	"github.com/pkg/errors"

	"github.com/ao9911/go-gin-gorm/pkg/log"
)

func NewRedis(config *Config) (*RedisStorage, error) {
	if config == nil {
		return nil, errors.New("init fail: config is nil")
	}

	return CreateRedisStorage(config)
}

func NewRedisClient(config *Config) (client *RedisStorage) {
	var err error
	client, err = CreateRedisStorage(config)
	if err != nil {
		log.Fatalf("NewRedisClient error %v", err)
	}
	return
}
