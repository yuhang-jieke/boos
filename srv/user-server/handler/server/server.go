package server

import (
	"context"
	"errors"

	__ "github.com/yuhang-jieke/boos/srv/proto"
	"github.com/yuhang-jieke/boos/srv/user-server/basic/config"
	"github.com/yuhang-jieke/boos/srv/user-server/model"
)

type Server struct {
	__.UnimplementedEcommerceServiceServer
}

// SayHello implements helloworld.GreeterServer
func (s *Server) AddTous(_ context.Context, in *__.AddTousReq) (*__.AddTousResp, error) {
	tous := model.Tou{
		Title:   in.Title,
		Content: in.Content,
		TypeId:  int(in.TypeId),
	}
	err := tous.TousAdd(config.DB)
	if err != nil {
		return nil, errors.New("发布失败")
	}
	return &__.AddTousResp{
		Message: "发布成功",
	}, nil
}
