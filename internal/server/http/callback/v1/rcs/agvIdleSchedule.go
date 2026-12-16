package rcs

import (
	"net/http"

	"pod2/internal/server/http/callback/v1/rcs/dto"

	"github.com/gin-gonic/gin"

	"pod2/log"
)

func (svc *Handler) AgvIdleSchedule(context *gin.Context) {
	var params dto.AgvCallbackParams
	if err := context.BindJSON(&params); err != nil {
		log.Logger.Errorf("RRCS request parameter parsing err: %v \n", err)
		context.JSON(http.StatusBadRequest, gin.H{
			"code":    "-1",
			"message": "失败:" + err.Error(),
			"reqCode": params.ReqCode,
		})
		return
	}

	// 直接删掉了，反正这张表，成功的也不需要存储。打完成的标记，还得考虑删除
	if err := svc.agvIdleScheduleTaskRepo.DeleteByAgvTaskID(params.TaskCode); err != nil {
		log.Logger.Errorf("AgvIdleScheduleTask.DeleteByAgvTaskID err: %v \n", err)
		return
	}

	agv, err := svc.agvRepo.GetAgvByAgvID(params.RobotCode)
	if err != nil {
		log.Logger.Errorf("Agv.GetAgvByAgvID err: %v. \nparams: %+v", err, params)
	}
	agv.IsIdleSchedule = -1
	agv.CurrentPosition = params.CurrentPositionCode
	if err = svc.agvRepo.UpdateAgvStatus(agv); err != nil {
		log.Logger.Errorf("Agv.UpdateAgvStatus err: %v. \nparams: %+v", err, params)
	}

	context.JSON(http.StatusOK, gin.H{
		"code":    "0",
		"message": "success",
		"reqCode": params.ReqCode,
		"data":    "响应成功",
	})
}
