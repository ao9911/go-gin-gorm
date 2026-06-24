package router

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ao9911/go-gin-gorm/dao"
	"github.com/ao9911/go-gin-gorm/model"
	"github.com/ao9911/go-gin-gorm/pkg/ecode"
	"github.com/ao9911/go-gin-gorm/pkg/log"
	"github.com/ao9911/go-gin-gorm/pkg/response"
	"github.com/ao9911/go-gin-gorm/service"
)

func SignUp(c *gin.Context) {
	var param model.SignupRequest
	// 获取参数&参数校验
	if err := c.ShouldBindJSON(&param); err != nil {
		log.Error("SignUp invalid param failed: %v", err)
		response.JSONFail(c, http.StatusBadRequest, ecode.CodeInvalidParam, nil)
		return
	}
	// 业务处理
	data, err := srv.SignUp(c, &param)
	if err != nil {
		if errors.Is(err, dao.ErrUserExist) {
			response.JSONFail(c, http.StatusBadRequest, ecode.CodeUserExist, nil)
			return
		}
		log.Error("SignUp failed: %v", err)
		response.JSONFail(c, http.StatusInternalServerError, ecode.CodeError, nil)
		return
	}
	// 返回结果
	response.JSONSuccess(c, data)
}

func Login(c *gin.Context) {
	var param model.LoginRequest
	// 获取参数&参数校验
	if err := c.ShouldBindJSON(&param); err != nil {
		log.Error("Login invalid param failed: %v", err)
		response.JSONFail(c, http.StatusBadRequest, ecode.CodeInvalidParam, nil)
		return
	}
	// 业务处理
	data, err := srv.Login(c, &param)
	if err != nil {
		if errors.Is(err, dao.ErrUserNotExist) {
			response.JSONFail(c, http.StatusBadRequest, ecode.CodeUserNotExist, nil)
			return
		}
		if errors.Is(err, service.ErrInvalidPassword) {
			response.JSONFail(c, http.StatusBadRequest, ecode.CodeInvalidPassword, nil)
			return
		}
		log.Error("Login failed: %v", err)
		response.JSONFail(c, http.StatusInternalServerError, ecode.CodeError, nil)
		return
	}
	// 返回结果
	response.JSONSuccess(c, data)
}
