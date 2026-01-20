package server

import (
	"context"

	"github.com/yuhang-jieke/weekdemo1/ziyan/user-server/basic/config"
	__ "github.com/yuhang-jieke/weekdemo1/ziyan/user-server/handler/proto"
	"github.com/yuhang-jieke/weekdemo1/ziyan/user-server/model"
)

type Server struct {
	__.UnimplementedUserServer
}

// SayHello implements helloworld.GreeterServer
func (s *Server) Create(_ context.Context, in *__.CreateReq) (*__.CreateResp, error) {
	user := model.Friend{
		Name: in.Name,
	}
	if err := user.Create(config.DB); err != nil {
		panic("添加失败")
	}
	return &__.CreateResp{
		Message: "添加成功",
	}, nil
}
