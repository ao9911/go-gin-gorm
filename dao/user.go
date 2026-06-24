package dao

import (
	"context"
	"errors"

	"github.com/ao9911/go-gin-gorm/model"
	"gorm.io/gorm"
)

var (
	// ErrUserExist 用户已存在
	ErrUserExist = errors.New("user already exists")
	// ErrUserNotExist 用户不存在
	ErrUserNotExist = errors.New("user not exists")
)

// 判断用户是否存在
func (d *Dao) CheckUserExist(ctx context.Context, username string) error {
	var count int64
	if err := d.mysql.WithContext(ctx).Model(&model.User{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrUserExist
	}
	return nil
}

// 创建用户
func (d *Dao) CreateUser(ctx context.Context, user *model.User) error {
	if err := d.mysql.WithContext(ctx).Create(user).Error; err != nil {
		return err
	}
	return nil
}

// 查询用户信息
func (d *Dao) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	if err := d.mysql.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		// 判断是否存在记录
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotExist
		}
		return nil, err
	}
	return &user, nil
}
