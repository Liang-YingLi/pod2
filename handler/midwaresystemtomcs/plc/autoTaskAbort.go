package plc

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/taskdao"
	"pod2/log"
	"strconv"
)

type AutoTaskAbortDTO struct {
	ReqCode    string `json:"reqCode"`
	ReqTime    string `json:"reqTime"`
	DeviceType string `json:"deviceType"`
	DeviceID   string `json:"deviceId"`
	Param      struct {
		TaskCode      string `json:"taskCode"`
		AutoTaskAbort string `json:"autoTaskAbort"`
	} `json:"param"`
}

func AutoTaskAbort(c *gin.Context) {
	var autoTaskAbortDTO AutoTaskAbortDTO
	if err := c.ShouldBindJSON(&autoTaskAbortDTO); err != nil {
		log.Logger.Errorf("%vAn error occurred while receiving the request parameters:%v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"reqCode": autoTaskAbortDTO.ReqCode,
			"code":    "-1",
			"message": "Error:" + err.Error(),
		})
		return
	}

	mainTask, _ := taskdao.NewMaintaskdao().GetMainTaskByTcsTaskID(autoTaskAbortDTO.Param.TaskCode)
	autoTaskAbort, _ := strconv.Atoi(autoTaskAbortDTO.Param.AutoTaskAbort)
	mainTask.TaskCancelStatus = autoTaskAbort
	if err := taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask); err != nil {
		log.Logger.Errorf("UpdateMainTaskTODB Error : %v", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    "0",
		"message": "success",
		"reqCode": autoTaskAbortDTO.ReqCode,
	})
}
