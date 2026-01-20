package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yuhang-jieke/weekdemo1/ziyan/api-getaway/basic/config"
	"github.com/yuhang-jieke/weekdemo1/ziyan/api-getaway/handler/request"

	__ "github.com/yuhang-jieke/weekdemo1/ziyan/user-server/handler/proto"
)

func Create(c *gin.Context) {
	var form request.Create
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	_, err := config.UserClient.Create(c, &__.CreateReq{
		Name: form.Name,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "添加失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "添加成功",
	})
	return
}
