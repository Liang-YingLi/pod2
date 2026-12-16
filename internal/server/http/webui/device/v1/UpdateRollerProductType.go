package controller

import (
	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/dto"
)

func (d *DeviceController) UpdateRollerProductType(c *gin.Context) (string, any, error) {
	var requestParam dto.UpdateRollerProductTypeRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}
	if err := d.Service.UpdateRollerProductType(requestParam.RollerID, requestParam.MaterialType); err != nil {
		return requestParam.ReqCode, nil, err
	}

	return requestParam.ReqCode, "", nil
}
