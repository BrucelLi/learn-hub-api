package user

import (
	"context"

	v1 "learn-hub-api/api/user/v1"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) CreateUser(ctx context.Context, req *v1.CreateUserReq) (res *v1.CreateUserRes, err error) {
	g.Log().Info(ctx, "CreateUser called", req)
	return &v1.CreateUserRes{}, nil
}
