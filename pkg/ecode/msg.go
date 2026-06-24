package ecode

var MsgFlags = map[int32]string{
	CodeSuccess:         "success",
	CodeInvalidParam:    "请求参数错误",
	CodeError:           "服务内部错误",
	CodeUserExist:       "用户名已存在",
	CodeUserNotExist:    "用户名不存在",
	CodeInvalidPassword: "用户名或密码错误",

	CodeNeedLogin:    "需要登录",
	CodeInvalidToken: "无效的token",
}

func GetMsg(code int32) string {
	msg, ok := MsgFlags[code]
	if ok {
		return msg
	}
	return MsgFlags[CodeError]
}
