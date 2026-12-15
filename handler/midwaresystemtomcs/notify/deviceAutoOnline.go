package notify

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/log"
)

type DeviceAutoOnlineDTO struct {
	ReqCode        string `json:"reqCode"`
	ReqTime        string `json:"reqTime"`
	DeviceType     string `json:"deviceType"`
	DeviceID       string `json:"deviceId"`
	ReadAutoOnline string `json:"readAutoOnline"`
}

func DeviceAutoOnline(c *gin.Context) {
	var deviceAutoOnlineDTO DeviceAutoOnlineDTO
	if err := c.ShouldBindJSON(&deviceAutoOnlineDTO); err != nil {
		log.Logger.Errorf("Failed to parse the request parameters of deviceAutoOnlineDTO. %v", err)
		return
	}
	// 不需要做什么处理，只需要发过来，又响应回去而已，确保网络正常

	c.JSON(http.StatusOK, gin.H{
		"reqCode": deviceAutoOnlineDTO.ReqCode,
		"code":    "0",
		"message": "success",
		"data": map[string]string{
			"readAutoOnline": deviceAutoOnlineDTO.ReadAutoOnline,
		},
	})
}
