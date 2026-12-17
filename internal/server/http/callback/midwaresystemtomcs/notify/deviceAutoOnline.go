package notify

import (
	"net/http"

	"pod2/internal/server/http/callback/midwaresystemtomcs/notify/dto"

	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/httpresp"
	"pod2/log"
)

func (svc *Handler) DeviceAutoOnline(c *gin.Context) {
	var deviceAutoOnlineDTO dto.DeviceAutoOnlineDTO
	if err := c.ShouldBindJSON(&deviceAutoOnlineDTO); err != nil {
		log.Logger.Errorf("Failed to parse the request parameters of deviceAutoOnlineDTO. %v", err)
		httpresp.Failure(c, http.StatusBadRequest, "参数解析错误: "+err.Error())
		return
	}
	// 不需要做什么处理，只需要发过来，又响应回去而已，确保网络正常

	httpresp.Success(c, map[string]string{
		"readAutoOnline": deviceAutoOnlineDTO.ReadAutoOnline,
	})
}
