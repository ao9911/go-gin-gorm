package service

import (
	"github.com/ao9911/go-gin-gorm/conf"
	"github.com/ao9911/go-gin-gorm/dao"
)

type Service struct {
	c   *conf.Config
	dao *dao.Dao
}

func New(c *conf.Config) (s *Service) {
	s = &Service{
		c:   c,
		dao: dao.New(c),
	}
	return
}

func (s *Service) Close() {

}
