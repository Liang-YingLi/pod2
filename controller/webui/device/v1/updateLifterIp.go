package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/db/model/basemodel"
	"pod2/log"
)

// 请求体的定义
type updateLifterIPAndLocationRequest struct {
	ReqCode     string `json:"reqCode"`
	ReqTime     string `json:"reqTime"`
	MachineName string `json:"machineName"`
	IP          string `json:"ip"`
	Location    string `json:"location"`
}

//// 验证IP地址是否有效
//func IsValidIP(ip string) bool {
//	parsedIP := net.ParseIP(ip)
//	return parsedIP != nil
//}

// 更新Lifter设备的IP地址
func (d *DeviceController) UpdateLifterIPAndLocation(c *gin.Context) {
	var requestParam updateLifterIPAndLocationRequest

	// 绑定请求体
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	if requestParam.IP != "" {
		// 校验IP格式
		if !IsValidIP(requestParam.IP) {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "Invalid IP format：IP standard format is xxx.xxx.xxx.xxx, where each xxx is an integer between 0 and 255"})
			return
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

		// 获取lifterID（假设从机器名的最后两位提取）
		var lifterID string
		if len(requestParam.MachineName) >= 2 {
			lifterID = requestParam.MachineName[len(requestParam.MachineName)-2:]
		} else {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "Machine name is too short"})
			return
		}

		// 创建更新的数据对象
		var lifter = basemodel.Lifter{
			LifterID: lifterID,
			LifterIP: requestParam.IP,
		}

		// 更新Lifter列表
		if err := d.Service.UpdateLifterList(&lifter); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

	}
	if requestParam.Location != "" {
		if !IsValidAddressCode(requestParam.Location) {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "Invalid Position format：\"Please ensure that the format is six digits followed by two uppercase English letters and then another six digits"})
			return
		}

		//isUsed, err := d.Service.IsLocationAlreadyUsed(requestParam.Location)
		//if err != nil {
		//	c.JSON(http.StatusInternalServerError, gin.H{"error": "Error checking Location usage"})
		//	return
		//}
		//if isUsed {
		//	c.JSON(http.StatusConflict, gin.H{"error": "Position is already in use by another port"})
		//	return
		//}

		var lifterID string
		if len(requestParam.MachineName) >= 2 {
			lifterID = requestParam.MachineName[len(requestParam.MachineName)-2:] // 获取最后两位字符串
		}

		lifter, _ := basedao.NewLifterDao().GetLifterByLifterID(lifterID)
		if len(lifter.LoadPortList) != 0 {
			for _, loadPort := range lifter.LoadPortList {
				err := basedao.NewPortDao().UpdatePortLocationTODB(loadPort, requestParam.Location)
				if err != nil {
					log.Logger.Errorf("Failed to update the port location.: %v", err)
				} else {
					log.Logger.Infof("Successfully updated the port location.\n: %v", err)
				}
			}
		} else if len(lifter.UnloadPortList) != 0 {
			for _, unloadPort := range lifter.UnloadPortList {
				err := basedao.NewPortDao().UpdatePortLocationTODB(unloadPort, requestParam.Location)
				if err != nil {
					log.Logger.Errorf("Failed to update the port location.: %v", err)
				} else {
					log.Logger.Infof("Successfully updated the port location.\n: %v", err)
				}
			}
		}

		if err := d.Service.UpdateLifterList(&lifter); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

	}
	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": requestParam.ReqCode,
		"code":    "0",
		"message": "success",
		"data":    "",
	})

}
