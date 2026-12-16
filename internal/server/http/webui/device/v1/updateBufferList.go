package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/dto"
)

func (d *DeviceController) UpdateBufferList(c *gin.Context) (string, any, error) {
	var requestParam dto.UpdateBufferListRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	enableStatus, _ := strconv.Atoi(requestParam.EnableStatus)
	var buffer = basemodel.Buffer{
		BufferID:     requestParam.MachineName,
		EnableStatus: int8(enableStatus),
	}
	//更新数据库里面设备的enable状态
	if err := d.Service.UpdateBufferEnableStatus(&buffer); err != nil {
		return requestParam.ReqCode, nil, apperr.Internal(err)
	}

	return requestParam.ReqCode, "", nil
}
