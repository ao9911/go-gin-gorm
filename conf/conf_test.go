package conf

import (
	"testing"

	"gopkg.in/ini.v1"
)

func init() {
	if err := ini.MapTo(Conf, "./local.ini"); err != nil {
		panic(err)
	}
}

// go test -v -run TestLog
func TestLog(t *testing.T) {
	t.Logf("Log.AppName: %s", Conf.Log.AppName)
	t.Logf("Log.LogPath: %s", Conf.Log.LogPath)
	t.Logf("Log.Debug: %v", Conf.Log.Debug)
	t.Logf("Log.MultiFile: %v", Conf.Log.MultiFile)
}

// go test -v -run TestHttpServer
func TestHttpServer(t *testing.T) {
	t.Logf("HttpServer.Addr: %s", Conf.HttpServer.Addr)
	t.Logf("HttpServer.ReadTimeout: %v", Conf.HttpServer.ReadTimeout)
	t.Logf("HttpServer.WriteTimeout: %v", Conf.HttpServer.WriteTimeout)
}

// go test -v -run TestAuth
func TestAuth(t *testing.T) {
	t.Logf("Auth.JwtExpire: %d", Conf.Auth.JwtExpire)
}

// go test -v -run TestMysql
func TestMysql(t *testing.T) {
	t.Logf("Mysql.DebugMode: %v", Conf.Mysql.DebugMode)
	t.Logf("Mysql.DriverName: %s", Conf.Mysql.DriverName)
	t.Logf("Mysql.DSN: %s", Conf.Mysql.DSN)
	t.Logf("Mysql.MaxIdleConns: %d", Conf.Mysql.MaxIdleConns)
	t.Logf("Mysql.MaxOpenConns: %d", Conf.Mysql.MaxOpenConns)
	t.Logf("Mysql.MaxLifetime: %v", Conf.Mysql.MaxLifetime)
	t.Logf("Mysql.MaxIdleTime: %v", Conf.Mysql.MaxIdleTime)
}

// go test -v -run TestRedis
func TestRedis(t *testing.T) {
	t.Logf("Redis.Host: %s", Conf.Redis.Host)
	t.Logf("Redis.Port: %d", Conf.Redis.Port)
	t.Logf("Redis.Password: %s", Conf.Redis.Password)
	t.Logf("Redis.DB: %d", Conf.Redis.DB)
	t.Logf("Redis.PoolSize: %d", Conf.Redis.PoolSize)
}
