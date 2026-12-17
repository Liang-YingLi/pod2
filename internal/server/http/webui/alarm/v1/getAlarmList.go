package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/alarm/v1/vo"
)

func (a *AlarmController) GetAlarmList(c *gin.Context) ([]*vo.AlarmVo, error) {
	alarmList, err := a.Service.GetAlarmList()
	if err != nil {
		return nil, apperr.Internal(err)
	}

	alarmVOList := make([]*vo.AlarmVo, 0, len(alarmList.AlarmList))
	for _, record := range alarmList.AlarmList {
		alarmVOList = append(alarmVOList, getAlarmRecordRespond(record))
	}

	return alarmVOList, nil
}

func getAlarmRecordRespond(record *basemodel.AlarmRecord) *vo.AlarmVo {
	return &vo.AlarmVo{
		AlarmID:    strconv.FormatUint(uint64(record.ID), 10),
		DeviceType: deviceTypeLabel(record.DeviceType),
		DeviceID:   record.DeviceID,
		AlarmCode:  record.AlarmCode,
		AlarmType:  record.RegisterKey,
		AlarmInfo:  record.AlarmInfo,
		Solution:   record.Solution,
		Level:      record.Level,
		CreateTime: record.CreateTime.Format("2006-01-02 15:04:05"),
	}
}

func deviceTypeLabel(deviceType string) string {
	switch deviceType {
	case "01":
		return "roller"
	case "02":
		return "buffer"
	case "03":
		return "lifter"
	default:
		return deviceType
	}
}
