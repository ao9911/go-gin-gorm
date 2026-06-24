package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ao9911/go-gin-gorm/pkg/ecode"
)

// Resp .
type Resp struct {
	Code int32       `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

// JSONResponse .
func JSONResponse(c *gin.Context, httpStatus int, ecode int32, msg string, data interface{}) {
	resp := &Resp{
		Code: ecode,
		Msg:  msg,
		Data: data,
	}
	c.JSON(httpStatus, resp)
}

// JSONSuccess .
func JSONSuccess(c *gin.Context, data interface{}) {
	JSONResponse(c, http.StatusOK, ecode.CodeSuccess, ecode.GetMsg(ecode.CodeSuccess), data)
}

// JSONFail .
func JSONFail(c *gin.Context, httpStatus int, code int32, data interface{}) {
	JSONResponse(c, httpStatus, code, ecode.GetMsg(code), data)
}
