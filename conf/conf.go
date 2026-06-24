package conf

import (
	"flag"
	"os"

	"gopkg.in/ini.v1"

	"github.com/ao9911/go-gin-gorm/pkg/database/gorm"
	"github.com/ao9911/go-gin-gorm/pkg/log"
	"github.com/ao9911/go-gin-gorm/pkg/transport/httpserver"
)

var (
	Conf     = &Config{}
	confPath string
)

type Config struct {
	Env        string             `ini:"env"`
	Log        *log.Config        `ini:"log"`
	HttpServer *httpserver.Config `ini:"httpServer"`
	Auth       *AuthConfig        `ini:"auth"`
	Mysql      *gorm.Config       `ini:"mysql"`
	Redis      *RedisConfig       `ini:"redis"`
}

type AuthConfig struct {
	JwtExpire int `ini:"jwt_expire"`
}

type RedisConfig struct {
	Host     string `ini:"host"`
	Port     int    `ini:"port"`
	Password string `ini:"password"`
	DB       int    `ini:"db"`
	PoolSize int    `ini:"poolSize"`
}

func init() {
	flag.StringVar(&confPath, "conf", "", "default config path")
}

// Init config from config file.
func Init() {
	// TODO 从配置中心获取配置文件
	deployEnv := os.Getenv("DEPLOY_ENV")

	if deployEnv == "" {
		deployEnv = "local"
	}
	switch deployEnv {
	case "local":
		confPath = "./conf/local.ini"
	case "develop":
		confPath = "./conf/dev.ini"
	case "qa":
		confPath = "./conf/qa.ini"
	case "test":
		confPath = "./conf/test.ini"
	case "staging":
		confPath = "./conf/staging.ini"
	case "prod":
		confPath = "./conf/prod.ini"
	}
	if err := ini.MapTo(Conf, confPath); err != nil {
		panic(err)
	}
	Conf.Env = deployEnv

}
