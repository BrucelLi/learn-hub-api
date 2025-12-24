package v1

import (
	"learn-hub-api/internal/enums"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateUserReq struct {
	g.Meta         `path:"/users" tags:"User" method:"post" summary:"Create a new user"`
	Username       string `v:"required#ReuiredUserName|max-length:50" dc:"user name"`
	Phone          string `v:"required|phone|max-length:20" dc:"user phone"`
	Password       string `v:"required|password3|ci|same:RepeatPassword" dc:"user password"`
	RepeatPassword string `v:"required|password3" dc:"user RepeatPassword"`
}

type CreateUserRes struct {
	Id int64 `json:"id"`
}

type UpdateUserReq struct {
	g.Meta   `path:"/users/{id}" tags:"User" method:"put" summary:"Update user info"`
	Id       int64            `v:"required|min:1" dc:"user id"`
	Username string           `v:"required#ReuiredUserName|max-length:50" dc:"user name"`
	Nickname string           `v:"max-length:50" dc:"user nickname"`
	Status   enums.UserStatus `v:"enums" dc:"user status"`
	Phone    string           `v:"phone|max-length:20" dc:"user phone"`
	Email    string           `v:"email|max-length:100" dc:"user email"`
	ImgUrl   string           `v:"url|max-length:255" dc:"user image url"`
}

type UpdateUserRes struct {
	Id int64 `json:"id"`
}
