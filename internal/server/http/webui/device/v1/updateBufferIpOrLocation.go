package controller

import (
	"net"
	"regexp"

	"github.com/gin-gonic/gin"

	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/dto"
)

func IsValidIP(ip string) bool {
	parsedIP := net.ParseIP(ip)
	// 如果 IP 为空或不是有效的IP，返回 false
	return parsedIP != nil
}

// IsValidAddressCode 验证地址码是否符合指定的格式
func IsValidAddressCode(code string) bool {
	// 定义正则表达式
	pattern := `^\d{6}[A-Z]{2}\d{6}$`
	// 编译正则表达式
	re := regexp.MustCompile(pattern)
	// 使用正则表达式匹配输入的地址码
	return re.MatchString(code)
}

// 更新设备IP和Location的API
func (d *DeviceController) UpdateBufferIPOrLocation(c *gin.Context) (string, any, error) {
	var requestParam dto.UpdateBufferIPOrLocationRequest

	// 绑定请求体
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	var success = 0

	if requestParam.IP != "" {
		// 1. 校验IP格式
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

		// 5. 创建更新的数据对象
		var buffer = basemodel.Buffer{
			BufferID: requestParam.MachineName,
			BufferIP: requestParam.IP,
		}

		// 6. 更新设备IP
		if err := d.Service.UpdateBufferList(&buffer); err != nil {
			return requestParam.ReqCode, nil, apperr.Internal(err)
		}

		success = 1
	}

	if requestParam.Location != "" {
		if !IsValidAddressCode(requestParam.Location) {
			return requestParam.ReqCode, nil, apperr.New(apperr.InvalidParams, "Invalid Position format：Please ensure that the format is six digits followed by two uppercase English letters and then another six digits")
		}

		if err := d.Service.UpdateBufferLocation(requestParam.MachineName, requestParam.AddressType, requestParam.Location); err != nil {
			return requestParam.ReqCode, nil, err
		}
		return requestParam.ReqCode, "", nil
	}

	if success == 1 {
		return requestParam.ReqCode, "", nil
	}

	return requestParam.ReqCode, nil, apperr.New(apperr.InvalidParams, "ip 和 location 不能同时为空")
}
