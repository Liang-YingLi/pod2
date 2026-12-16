package plc

import (
	"net/http"
	"strconv"

	"pod2/internal/server/http/callback/midwaresystemtomcs/plc/dto"

	"github.com/gin-gonic/gin"

	"pod2/log"
)

func (svc *Handler) AutoTaskAbort(c *gin.Context) {
	var autoTaskAbortDTO dto.AutoTaskAbortDTO
	if err := c.ShouldBindJSON(&autoTaskAbortDTO); err != nil {
		log.Logger.Errorf("%vAn error occurred while receiving the request parameters:%v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"reqCode": autoTaskAbortDTO.ReqCode,
			"code":    "-1",
			"message": "Error:" + err.Error(),
		})
		return
	}

	mainTask, _ := svc.mainTaskRepo.GetMainTaskByTcsTaskID(autoTaskAbortDTO.Param.TaskCode)
	autoTaskAbort, _ := strconv.Atoi(autoTaskAbortDTO.Param.AutoTaskAbort)
	mainTask.TaskCancelStatus = autoTaskAbort
	if err := svc.mainTaskRepo.UpdateMainTaskTODB(mainTask); err != nil {
		log.Logger.Errorf("UpdateMainTaskTODB Error : %v", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    "0",
		"message": "success",
		"reqCode": autoTaskAbortDTO.ReqCode,
	})
}
