package notify

import (
	"net/http"

	"pod2/internal/server/http/callback/midwaresystemtomcs/notify/dto"

	"github.com/gin-gonic/gin"

	"pod2/log"
)

func (svc *Handler) DeviceAutoOnline(c *gin.Context) {
	var deviceAutoOnlineDTO dto.DeviceAutoOnlineDTO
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
