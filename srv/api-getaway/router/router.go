package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yuhang-jieke/boos/srv/api-getaway/handler/server"
)

func Router() *gin.Engine {
	r := gin.Default()
	r.POST("tous/add", server.TousAdd)
	return r

}
