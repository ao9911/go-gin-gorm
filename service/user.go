package service

import (
	"context"
	"errors"

	"github.com/ao9911/go-gin-gorm/model"
	"github.com/ao9911/go-gin-gorm/pkg/jwt"
	"github.com/ao9911/go-gin-gorm/pkg/snowflake"
	"github.com/ao9911/go-gin-gorm/pkg/util"
)

var (
	// ErrInvalidPassword 密码错误
	ErrInvalidPassword = errors.New("invalid password")
)

func (s *Service) SignUp(ctx context.Context, param *model.SignupRequest) (*model.SignupResponse, error) {
	// 判断用户是否存在
	if err := s.dao.CheckUserExist(ctx, param.Username); err != nil {
		return nil, err
	}
	// 创建用户实例
	userID := snowflake.GenID()
	password := util.EncodeMD5(param.Password)
	user := &model.User{
		UserID:   userID,
		Username: param.Username,
		Password: password,
	}
	if err := s.dao.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	// 返回结果
	return &model.SignupResponse{
		UserID:   user.UserID,
		Username: user.Username,
	}, nil
}

func (s *Service) Login(ctx context.Context, param *model.LoginRequest) (*model.LoginResponse, error) {
	// 查询用户信息
	user, err := s.dao.GetUserByUsername(ctx, param.Username)
	if err != nil {
		return nil, err
	}
	// 校验密码
	if user.Password != util.EncodeMD5(param.Password) {
		return nil, ErrInvalidPassword
	}
	// 生成token
	token, err := jwt.GenToken(s.c, user.UserID, user.Username)
	if err != nil {
		return nil, err
	}
	// 返回结果
	return &model.LoginResponse{
		Token: token,
	}, nil
}
