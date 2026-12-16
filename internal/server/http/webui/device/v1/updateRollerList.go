package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/dto"
)

func (d *DeviceController) UpdateRollerList(c *gin.Context) (string, any, error) {
	var requestParam dto.UpdateRollerListRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	enableStatus, _ := strconv.Atoi(requestParam.EnableStatus)
	var roller = basemodel.Roller{
		RollerID:     requestParam.RollerID,
		EnableStatus: int32(enableStatus),
	}

	if err := d.Service.UpdateRollerList(&roller); err != nil {
		return requestParam.ReqCode, nil, apperr.Internal(err)
	}

	return requestParam.ReqCode, "", nil
}
