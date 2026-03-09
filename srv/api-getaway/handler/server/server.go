package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yuhang-jieke/boos/srv/api-getaway/basic/config"
	__ "github.com/yuhang-jieke/boos/srv/proto"
	"github.com/yuhang-jieke/cms/srv/handler/request"
)

func TousAdd(c *gin.Context) {
	var form request.ContentAdd
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	_, err := config.TousClient.AddTous(c, &__.AddTousReq{
		Title:   form.Title,
		Content: form.Content,
		TypeId:  int64(form.CateGoryId),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "发布失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "发布成功",
	})
	return
}
