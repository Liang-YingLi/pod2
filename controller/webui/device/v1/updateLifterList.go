package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/basemodel"
	"pod2/global"
	"pod2/log"
	"pod2/service/taskhandler"
	"strconv"
)

type updateLifterListRequest struct {
	ReqCode      string `json:"reqCode"`
	ReqTime      string `json:"reqTime"`
	MachineName  string `json:"machineName"`
	EnableStatus string `json:"enableStatus"`
}

func (d *DeviceController) UpdateLifterList(c *gin.Context) {
	var requestParam updateLifterListRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var lifterID string
	if len(requestParam.MachineName) >= 2 {
		lifterID = requestParam.MachineName[len(requestParam.MachineName)-2:] // 获取最后两位字符串
	}
	enableStatus, _ := strconv.Atoi(requestParam.EnableStatus)

	var lifter = basemodel.Lifter{
		LifterID:     lifterID,
		EnableStatus: int8(enableStatus),
	}
	//更新数据库里面设备的enable状态
	if err := d.Service.UpdateLifterList(&lifter); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	//关锁时删除空任务并且解锁后端数据库设备锁
	if lifter.EnableStatus == -1 {
		liftera, daoErr := basedao.NewLifterDao().GetLifterByLifterID(lifterID)
		if daoErr != nil {
			log.Logger.Errorf("GetlifterBylifterID err: %v", daoErr)
		}
		for _, v := range liftera.PortList {
			maintasks, _ := taskdao.NewMaintaskdao().GetMainTasksByPortID(v)
			for _, maintask := range maintasks {
				if maintask.Status == global.Raw {
					err := taskdao.NewMaintaskdao().Delete(maintask)
					if ok := taskhandler.ReleaseLock(maintask); !ok {
						continue
					}
					if err != nil {
						log.Logger.Errorf("Error deleting main task: %v\n", err)
					}
				}
			}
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
