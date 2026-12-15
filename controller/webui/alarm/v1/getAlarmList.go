package v1

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/controller/webui/alarm/v1/vo"
	"pod2/db/dao/basedao"
	"pod2/db/model/basemodel"
)

func (a *AlarmController) GetAlarmList(c *gin.Context) {
	alarmList, err := a.Service.GetAlarmList()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var alarmVOList []*vo.AlarmVo
	for _, alarm := range alarmList.AlarmList {
		alarmVOList = append(alarmVOList, getAlarmListRespond(alarm)...)
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": c.Query("reqCode"),
		"code":    "0",
		"message": "success",
		"data":    alarmVOList,
	})
}

func getAlarmListRespond(alarm *basemodel.DeviceWarningAlarm) []*vo.AlarmVo {
	var alarmVOList []*vo.AlarmVo
	var deviceType string

	alarmIDStr := fmt.Sprintf("%d", alarm.ID)
	// 将 alarm.CreateTime 格式化为字符串
	createTimeStr := alarm.CreateTime.Format("2006-01-02 15:04:05")
	if alarm.DeviceType == "01" {
		deviceType = "roller"
	} else if alarm.DeviceType == "02" {
		deviceType = "buffer"
	} else if alarm.DeviceType == "03" {
		deviceType = "lifter"
	}

	// 设备警告码字段可能包含多个非空警告码
	if alarm.WriteWarningCode1 != "" && alarm.WriteWarningCode1 != "0000000000000000" {
		alarmInfo, _ := basedao.NewAlarmInfoDao().GetAlarmInfoByCodeAndType(alarm.WriteWarningCode1, "WriteWarningCode1", alarm.DeviceType)
		alarmVOList = append(alarmVOList, &vo.AlarmVo{
			AlarmID:    alarmIDStr,
			DeviceType: deviceType,
			DeviceID:   alarm.DeviceID,
			AlarmCode:  alarm.WriteWarningCode1,
			AlarmType:  "WriteWarningCode1", // 或根据业务需求调整类型
			AlarmInfo:  alarmInfo.AlarmInfo, // 自定义报警信息
			Solution:   alarmInfo.Solution,
			CreateTime: createTimeStr,
		})
	}
	if alarm.WriteAlarmCode1 != "" && alarm.WriteAlarmCode1 != "0000000000000000" {
		alarmInfo, _ := basedao.NewAlarmInfoDao().GetAlarmInfoByCodeAndType(alarm.WriteAlarmCode1, "WriteAlarmCode1", alarm.DeviceType)
		alarmVOList = append(alarmVOList, &vo.AlarmVo{
			AlarmID:    alarmIDStr,
			DeviceType: deviceType,
			DeviceID:   alarm.DeviceID,
			AlarmCode:  alarm.WriteAlarmCode1,
			AlarmType:  "WriteAlarmCode1",   // 或根据业务需求调整类型
			AlarmInfo:  alarmInfo.AlarmInfo, // 自定义报警信息
			Solution:   alarmInfo.Solution,
			CreateTime: createTimeStr,
		})
	}
	if alarm.ReadWarningCode1 != "" && alarm.ReadWarningCode1 != "0000000000000000" {
		alarmInfo, _ := basedao.NewAlarmInfoDao().GetAlarmInfoByCodeAndType(alarm.ReadWarningCode1, "ReadWarningCode1", alarm.DeviceType)
		alarmVOList = append(alarmVOList, &vo.AlarmVo{
			AlarmID:    alarmIDStr,
			DeviceType: deviceType,
			DeviceID:   alarm.DeviceID,
			AlarmCode:  alarm.ReadWarningCode1,
			AlarmType:  "ReadWarningCode1",  // 或根据业务需求调整类型
			AlarmInfo:  alarmInfo.AlarmInfo, // 自定义报警信息
			Solution:   alarmInfo.Solution,
			CreateTime: createTimeStr,
		})
	}
	if alarm.ReadWarningCode2 != "" && alarm.ReadWarningCode2 != "0000000000000000" {
		alarmInfo, _ := basedao.NewAlarmInfoDao().GetAlarmInfoByCodeAndType(alarm.ReadWarningCode2, "ReadWarningCode2", alarm.DeviceType)
		alarmVOList = append(alarmVOList, &vo.AlarmVo{
			AlarmID:    alarmIDStr,
			DeviceType: deviceType,
			DeviceID:   alarm.DeviceID,
			AlarmCode:  alarm.ReadWarningCode2,
			AlarmType:  "ReadWarningCode2",  // 或根据业务需求调整类型
			AlarmInfo:  alarmInfo.AlarmInfo, // 自定义报警信息
			Solution:   alarmInfo.Solution,
			CreateTime: createTimeStr,
		})
	}
	if alarm.ReadAlarmCode1 != "" && alarm.ReadAlarmCode1 != "0000000000000000" {
		alarmInfo, _ := basedao.NewAlarmInfoDao().GetAlarmInfoByCodeAndType(alarm.ReadAlarmCode1, "ReadAlarmCode1", alarm.DeviceType)
		alarmVOList = append(alarmVOList, &vo.AlarmVo{
			AlarmID:    alarmIDStr,
			DeviceType: deviceType,
			DeviceID:   alarm.DeviceID,
			AlarmCode:  alarm.ReadAlarmCode1,
			AlarmType:  "ReadAlarmCode1",    // 或根据业务需求调整类型
			AlarmInfo:  alarmInfo.AlarmInfo, // 自定义报警信息
			Solution:   alarmInfo.Solution,
			CreateTime: createTimeStr,
		})
	}
	if alarm.ReadAlarmCode2 != "" && alarm.ReadAlarmCode2 != "0000000000000000" {
		alarmInfo, _ := basedao.NewAlarmInfoDao().GetAlarmInfoByCodeAndType(alarm.ReadAlarmCode2, "ReadAlarmCode2", alarm.DeviceType)
		alarmVOList = append(alarmVOList, &vo.AlarmVo{
			AlarmID:    alarmIDStr,
			DeviceType: deviceType,
			DeviceID:   alarm.DeviceID,
			AlarmCode:  alarm.ReadAlarmCode2,
			AlarmType:  "ReadAlarmCode2",    // 或根据业务需求调整类型
			AlarmInfo:  alarmInfo.AlarmInfo, // 自定义报警信息
			Solution:   alarmInfo.Solution,
			CreateTime: createTimeStr,
		})
	}
	if alarm.ReadAlarmCode3 != "" && alarm.ReadAlarmCode3 != "0000000000000000" {
		alarmInfo, _ := basedao.NewAlarmInfoDao().GetAlarmInfoByCodeAndType(alarm.ReadAlarmCode3, "ReadAlarmCode3", alarm.DeviceType)
		alarmVOList = append(alarmVOList, &vo.AlarmVo{
			AlarmID:    alarmIDStr,
			DeviceType: deviceType,
			DeviceID:   alarm.DeviceID,
			AlarmCode:  alarm.ReadAlarmCode3,
			AlarmType:  "ReadAlarmCode3",    // 或根据业务需求调整类型
			AlarmInfo:  alarmInfo.AlarmInfo, // 自定义报警信息
			Solution:   alarmInfo.Solution,
			CreateTime: createTimeStr,
		})
	}
	if alarm.ReadAlarmCode4 != "" && alarm.ReadAlarmCode4 != "0000000000000000" {
		alarmInfo, _ := basedao.NewAlarmInfoDao().GetAlarmInfoByCodeAndType(alarm.ReadAlarmCode4, "ReadAlarmCode4", alarm.DeviceType)
		alarmVOList = append(alarmVOList, &vo.AlarmVo{
			AlarmID:    alarmIDStr,
			DeviceType: deviceType,
			DeviceID:   alarm.DeviceID,
			AlarmCode:  alarm.ReadAlarmCode4,
			AlarmType:  "ReadAlarmCode4",    // 或根据业务需求调整类型
			AlarmInfo:  alarmInfo.AlarmInfo, // 自定义报警信息
			Solution:   alarmInfo.Solution,
			CreateTime: createTimeStr,
		})
	}
	if alarm.ReadAlarmCode5 != "" && alarm.ReadAlarmCode5 != "0000000000000000" {
		alarmInfo, _ := basedao.NewAlarmInfoDao().GetAlarmInfoByCodeAndType(alarm.ReadAlarmCode5, "ReadAlarmCode5", alarm.DeviceType)
		alarmVOList = append(alarmVOList, &vo.AlarmVo{
			AlarmID:    alarmIDStr,
			DeviceType: deviceType,
			DeviceID:   alarm.DeviceID,
			AlarmCode:  alarm.ReadAlarmCode5,
			AlarmType:  "ReadAlarmCode5",    // 或根据业务需求调整类型
			AlarmInfo:  alarmInfo.AlarmInfo, // 自定义报警信息
			Solution:   alarmInfo.Solution,
			CreateTime: createTimeStr,
		})
	}

	return alarmVOList
}
