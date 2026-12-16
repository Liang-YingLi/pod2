package controller

import (
	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/dto"
)

func (d *DeviceController) UpdateRollerLimit(c *gin.Context) (string, any, error) {
	var requestParam dto.UpdateRollerLimitRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	if err := d.Service.UpdateRollerLimit(
		requestParam.BufferVulcan,
		requestParam.BufferUmbriel,
		requestParam.LifterVulcan,
		requestParam.LifterUmbriel,
	); err != nil {
		return requestParam.ReqCode, nil, err
	}

	return requestParam.ReqCode, "", nil
}
