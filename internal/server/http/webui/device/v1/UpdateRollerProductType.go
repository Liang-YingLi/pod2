package controller

import (
	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/dto"
)

func (d *DeviceController) UpdateRollerProductType(c *gin.Context) (string, error) {
	var requestParam dto.UpdateRollerProductTypeRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return "", apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}
	if err := d.Service.UpdateRollerProductType(requestParam.RollerID, requestParam.MaterialType); err != nil {
		return "", err
	}

	return "", nil
}
