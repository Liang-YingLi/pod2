package controller

import (
	"github.com/gin-gonic/gin"
	"net"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/db/model/basemodel"
	"pod2/log"
	"regexp"
)

type updateBufferIPOrLocationRequest struct {
	ReqCode     string `json:"reqCode"`
	ReqTime     string `json:"reqTime"`
	MachineName string `json:"machineName"`
	IP          string `json:"ip"`
	AddressType string `json:"addressType"`
	Location    string `json:"location"`
}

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
func (d *DeviceController) UpdateBufferIPOrLocation(c *gin.Context) {
	var requestParam updateBufferIPOrLocationRequest

	// 绑定请求体
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var success = 0
	var flag = 0

	if requestParam.IP != "" {
		// 1. 校验IP格式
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

		// 5. 创建更新的数据对象
		var buffer = basemodel.Buffer{
			BufferID: requestParam.MachineName,
			BufferIP: requestParam.IP,
		}

		// 6. 更新设备IP
		if err := d.Service.UpdateBufferList(&buffer); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		success = 1
		//// 返回成功的响应
		//c.JSON(http.StatusOK, gin.H{
		//	"reqCode": requestParam.ReqCode,
		//	"code":    "0",
		//	"message": "success",
		//	"data":    nil,
		//})
	}

	if requestParam.Location != "" {
		if !IsValidAddressCode(requestParam.Location) {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "Invalid Position format：Please ensure that the format is six digits followed by two uppercase English letters and then another six digits"})
			return
		}

		//isUsed, err := d.Service.IsLocationAlreadyUsed(requestParam.Location)
		//if err != nil {
		//	c.JSON(http.StatusInternalServerError, gin.H{"error": "Error checking Location usage"})
		//	return
		//}
		//if isUsed {
		//	c.JSON(http.StatusConflict, gin.H{"error": "Location is already in use by another port"})
		//	return
		//}

		buffer, _ := basedao.NewBufferDao().GetBufferByBufferID(requestParam.MachineName)

		if requestParam.AddressType == "fa" { //改为fa
			flag = 1
			for _, loadPortID := range buffer.LoadPortList {
				err := basedao.NewPortDao().UpdateFALocationTODB(loadPortID, requestParam.Location)
				if err != nil {
					log.Logger.Errorf("Failed to update the port location.: %v", err)
				} else {
					log.Logger.Infof("Successfully updated the port location.: %v", err)
				}
			}
			for _, unloadPortID := range buffer.UnloadPortList {
				err := basedao.NewPortDao().UpdateFALocationTODB(unloadPortID, requestParam.Location)
				if err != nil {
					log.Logger.Errorf("Failed to update the port location.: %v", err)
				} else {
					log.Logger.Infof("Successfully updated the port location.: %v", err)
				}
			}
		} else if requestParam.AddressType == "load" {
			flag = 1
			for _, loadPortID := range buffer.LoadPortList {
				err := basedao.NewPortDao().UpdatePortLocationTODB(loadPortID, requestParam.Location)
				if err != nil {
					log.Logger.Errorf("Failed to update the port location.: %v", err)
				} else {
					log.Logger.Infof("Successfully updated the port location.: %v", err)
				}
			}
		} else if requestParam.AddressType == "unload" {
			flag = 1
			for _, unloadPortID := range buffer.UnloadPortList {
				err := basedao.NewPortDao().UpdatePortLocationTODB(unloadPortID, requestParam.Location)
				if err != nil {
					log.Logger.Errorf("Failed to update the port location.: %v", err)
				} else {
					log.Logger.Infof("Successfully updated the port location.: %v", err)
				}
			}
		} else {
			flag = 0
		}

		if flag == 1 {
			// 指针类型数据，c.json会自动序列化处理
			c.JSON(http.StatusOK, gin.H{
				"reqCode": requestParam.ReqCode,
				"code":    "0",
				"message": "success",
				"data":    "",
			})
		} else {
			// 指针类型数据，c.json会自动序列化处理
			c.JSON(http.StatusBadRequest, gin.H{
				"reqCode": requestParam.ReqCode,
				"code":    "0",
				"message": "fail",
				"data":    "addressType wrong",
			})
		}
	}

	if success == 1 && flag == 0 {
		// 指针类型数据，c.json会自动序列化处理
		c.JSON(http.StatusOK, gin.H{
			"reqCode": requestParam.ReqCode,
			"code":    "0",
			"message": "success",
			"data":    "",
		})
	}

}
