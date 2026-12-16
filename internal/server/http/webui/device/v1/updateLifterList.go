package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/dto"
)

func (d *DeviceController) UpdateLifterList(c *gin.Context) (string, any, error) {
	var requestParam dto.UpdateLifterListRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	var lifterID string
	if len(requestParam.MachineName) >= 2 {
		lifterID = requestParam.MachineName[len(requestParam.MachineName)-2:] // 获取最后两位字符串
	}
	enableStatus, _ := strconv.Atoi(requestParam.EnableStatus)

	var lifter = basemodel.Lifter{
		LifterID:     lifterID,
		EnableStatus: int8(enableStatus),
	}
	//更新数据库里面设备的enable状态
	if err := d.Service.UpdateLifterEnableStatus(&lifter); err != nil {
		return requestParam.ReqCode, nil, apperr.Internal(err)
	}

	return requestParam.ReqCode, "", nil
}
