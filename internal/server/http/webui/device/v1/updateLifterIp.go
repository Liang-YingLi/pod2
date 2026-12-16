package controller

import (
	"github.com/gin-gonic/gin"

	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/dto"
)

// 更新Lifter设备的IP地址
func (d *DeviceController) UpdateLifterIPAndLocation(c *gin.Context) (string, any, error) {
	var requestParam dto.UpdateLifterIPAndLocationRequest

	// 绑定请求体
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	if requestParam.IP != "" {
		// 校验IP格式
		if !IsValidIP(requestParam.IP) {
			return requestParam.ReqCode, nil, apperr.New(apperr.InvalidParams, "Invalid IP format：IP standard format is xxx.xxx.xxx.xxx, where each xxx is an integer between 0 and 255")
		}

		isUsed, err := d.Service.IsIPAlreadyUsed(requestParam.IP)
		if err != nil {
			return requestParam.ReqCode, nil, apperr.Internal(err)
		}
		if isUsed {
			return requestParam.ReqCode, nil, apperr.New(apperr.ResourceConflict, "IP is already in use by another device")
		}

		// 获取lifterID（假设从机器名的最后两位提取）
		var lifterID string
		if len(requestParam.MachineName) >= 2 {
			lifterID = requestParam.MachineName[len(requestParam.MachineName)-2:]
		} else {
			return requestParam.ReqCode, nil, apperr.New(apperr.InvalidParams, "Machine name is too short")
		}

		// 创建更新的数据对象
		var lifter = basemodel.Lifter{
			LifterID: lifterID,
			LifterIP: requestParam.IP,
		}

		// 更新Lifter列表
		if err := d.Service.UpdateLifterList(&lifter); err != nil {
			return requestParam.ReqCode, nil, apperr.Internal(err)
		}
	}
	if requestParam.Location != "" {
		if !IsValidAddressCode(requestParam.Location) {
			return requestParam.ReqCode, nil, apperr.New(apperr.InvalidParams, "Invalid Position format：Please ensure that the format is six digits followed by two uppercase English letters and then another six digits")
		}

		if err := d.Service.UpdateLifterLocation(requestParam.MachineName, requestParam.Location); err != nil {
			return requestParam.ReqCode, nil, err
		}
	}

	return requestParam.ReqCode, "", nil
}
