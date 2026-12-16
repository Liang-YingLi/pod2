package controller

import (
	"regexp"

	"github.com/gin-gonic/gin"

	bizdto "pod2/internal/biz/webui/device/dto"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/dto"
)

func (d *DeviceController) UpdateRollerLocation(c *gin.Context) (string, any, error) {
	var requestParam dto.UpdateRollerLocationRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	var location = bizdto.LocationDTO{
		ReqCode:     requestParam.ReqCode,
		ReqTime:     requestParam.ReqTime,
		MachineName: requestParam.MachineName,
		StressType:  requestParam.StressType,
		Location:    requestParam.Location,
	}

	locationRegex := `^\d{6}[A-Z]{2}\d{6}$`
	match, err := regexp.MatchString(locationRegex, location.Location)
	if err != nil {
		return requestParam.ReqCode, nil, apperr.Internal(err)
	}
	if !match {
		return requestParam.ReqCode, nil, apperr.New(apperr.InvalidParams, "Please ensure that the format is six digits followed by two uppercase English letters and then another six digits.")
	}

	if err := d.Service.UpdateRollerLocation(&location); err != nil {
		return requestParam.ReqCode, nil, apperr.Internal(err)
	}

	return requestParam.ReqCode, "", nil
}
