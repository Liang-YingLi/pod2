package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/service/webui/device/dto"
	"regexp"
)

type updateRollerLocationRequest struct {
	ReqCode     string `json:"reqCode"`
	ReqTime     string `json:"reqTime"`
	MachineName string `json:"machineName"`
	StressType  string `json:"stressType"`
	Location    string `json:"location"`
}

func (d *DeviceController) UpdateRollerLocation(c *gin.Context) {
	var requestParam updateRollerLocationRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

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
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please ensure that the format is six digits followed by two uppercase English letters and then another six digits."})
		return
	}

	if err := d.Service.UpdateRollerLocation(&Location); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": requestParam.ReqCode,
		"code":    "0",
		"message": "success",
		"data":    "",
	})
}
