package controller

import (
	"github.com/gin-gonic/gin"
	"net"
	"net/http"
	"pod2/db/model/basemodel"
	"pod2/service/webui/device/dto"
	"regexp"
)

type updateRollerIPRequest struct {
	ReqCode     string `json:"reqCode"`
	ReqTime     string `json:"reqTime"`
	MachineName string `json:"machineName"`
	IP          string `json:"ip"`
	StressType  string `json:"stressType"`
	Location    string `json:"location"`
}

func (d *DeviceController) UpdateRollerIPOrLocation(c *gin.Context) {
	var requestParam updateRollerIPRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if requestParam.IP != "" {
		if net.ParseIP(requestParam.IP) == nil {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "Invalid IP format：IP standard format is xxx.xxx.xxx.xxx, where each xxx is an integer between 0 and 255"})
			return
		}
		var roller = basemodel.Roller{
			RollerID: requestParam.MachineName,
			RollerIP: requestParam.IP,
		}

		isUsed, err := d.Service.IsIPAlreadyUsed(requestParam.IP)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error checking IP usage"})
			return
		}
		if isUsed {
			c.JSON(http.StatusConflict, gin.H{"error": "IP is already in use by another device"})
			return
		}

		if err := d.Service.UpdateRollerIP(&roller); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	if requestParam.StressType != "" {
		var Location = dto.LocationDTO{
			ReqCode:     requestParam.ReqCode,
			ReqTime:     requestParam.ReqTime,
			MachineName: requestParam.MachineName,
			StressType:  requestParam.StressType,
			Location:    requestParam.Location,
		}
		locationRegex := `^\d{6}[A-Z]{2}\d{6}$`
		match, err := regexp.MatchString(locationRegex, Location.Location)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Match error"})
			return
		}
		if !match {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "Invalid Position format：Please ensure that the format is six digits followed by two uppercase English letters and then another six digits"})
			return
		}

		//isUsed, errLo := d.Service.IsLocationAlreadyUsed(requestParam.Location)
		//if errLo != nil {
		//	c.JSON(http.StatusInternalServerError, gin.H{"error": "Error checking Location usage"})
		//	return
		//}
		//if isUsed {
		//	c.JSON(http.StatusConflict, gin.H{"error": "Position is already in use by another port"})
		//	return
		//}

		if err := d.Service.UpdateRollerLocation(&Location); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

	}
	// 指针类型数据，c.json会自动序列化处理
	type Response struct {
		ReqCode string `json:"reqCode"`
		Code    string `json:"code"`
		Message string `json:"message"`
		Data    string `json:"data"`
	}
	resp := Response{
		ReqCode: requestParam.ReqCode,
		Code:    "0",
		Message: "success",
		Data:    "",
	}
	c.JSON(http.StatusOK, resp)
}
