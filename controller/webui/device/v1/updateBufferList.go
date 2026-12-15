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

type UpdateBufferListRequest struct {
	ReqCode      string `json:"reqCode"`
	ReqTime      string `json:"reqTime"`
	MachineName  string `json:"machineName"`
	EnableStatus string `json:"enableStatus"`
}

func (d *DeviceController) UpdateBufferList(c *gin.Context) {
	var requestParam UpdateBufferListRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	enableStatus, _ := strconv.Atoi(requestParam.EnableStatus)
	var buffer = basemodel.Buffer{
		BufferID:     requestParam.MachineName,
		EnableStatus: int8(enableStatus),
	}
	//更新数据库里面设备的enable状态
	if err := d.Service.UpdateBufferList(&buffer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	//关锁时删除空任务并且解锁后端数据库设备锁
	if buffer.EnableStatus == -1 {
		buffera, daoErr := basedao.NewBufferDao().GetBufferByBufferID(requestParam.MachineName)
		if daoErr != nil {
			log.Logger.Errorf("GetBufferByBufferID err: %v", daoErr)
		}
		for _, v := range buffera.PortList {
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
