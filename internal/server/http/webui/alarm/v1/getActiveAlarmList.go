package v1

import (
	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/alarm/v1/vo"
)

func (a *AlarmController) GetActiveAlarmList(c *gin.Context) ([]*vo.ActiveAlarmVo, error) {
	activeAlarms, err := a.Service.GetActiveAlarmList()
	if err != nil {
		return nil, apperr.Internal(err)
	}

	result := make([]*vo.ActiveAlarmVo, 0, len(activeAlarms))
	for _, alarm := range activeAlarms {
		result = append(result, &vo.ActiveAlarmVo{
			DeviceType:  deviceTypeLabel(alarm.DeviceType),
			DeviceID:    alarm.DeviceID,
			RegisterKey: alarm.RegisterKey,
			BitNo:       alarm.BitNo,
			AlarmCode:   alarm.AlarmCode,
			AlarmInfo:   alarm.AlarmInfo,
			Solution:    alarm.Solution,
			Level:       alarm.Level,
		})
	}
	return result, nil
}
