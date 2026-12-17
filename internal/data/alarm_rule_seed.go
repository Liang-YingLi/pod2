package data

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"pod2/internal/model/basemodel"
)

func seedAlarmRules(db *gorm.DB) error {
	now := time.Now()
	rules := []basemodel.AlarmRule{
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 0, Level: "alarm", AlarmCode: "M80", AlarmInfo: "EMO異常-M80", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 1, Level: "alarm", AlarmCode: "M81", AlarmInfo: "上層滾筒步進異常-M81", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 2, Level: "alarm", AlarmCode: "M82", AlarmInfo: "下層滾筒步進異常-M82", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 3, Level: "alarm", AlarmCode: "M83", AlarmInfo: "上層定位步進異常-M83", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 4, Level: "alarm", AlarmCode: "M84", AlarmInfo: "下層定位步進異常-M84", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 5, Level: "alarm", AlarmCode: "M85", AlarmInfo: "上層入料动作超时-M85", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 6, Level: "alarm", AlarmCode: "M86", AlarmInfo: "上層出料动作超时-M86", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 7, Level: "alarm", AlarmCode: "M87", AlarmInfo: "下層入料动作超时-M87", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 8, Level: "alarm", AlarmCode: "M88", AlarmInfo: "下層出料动作超时-M88", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 10, Level: "alarm", AlarmCode: "M90", AlarmInfo: "與MCS通訊異常-M90", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 13, Level: "alarm", AlarmInfo: "（MCS）[任務]人工操作等待MCS回復超時", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 14, Level: "alarm", AlarmCode: "M94", AlarmInfo: "上層產品狀態未確認-M94", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode1", BitNo: 15, Level: "alarm", AlarmCode: "M95", AlarmInfo: "下層產品狀態未確認-M95", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode2", BitNo: 2, Level: "alarm", AlarmInfo: "上層入料銜接側安全信號異常", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode2", BitNo: 3, Level: "alarm", AlarmInfo: "上層出料銜接側安全信號異常", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode2", BitNo: 4, Level: "alarm", AlarmInfo: "下層入料銜接側安全信號異常", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode2", BitNo: 5, Level: "alarm", AlarmInfo: "下層出料銜接側安全信號異常", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode2", BitNo: 6, Level: "alarm", AlarmInfo: "上層物料超出右安全檢", Enabled: true, CreateTime: now, UpdateTime: now},
		{DeviceType: "01", RegisterKey: "readAlarmCode2", BitNo: 7, Level: "alarm", AlarmInfo: "下層物料超出右安全檢", Enabled: true, CreateTime: now, UpdateTime: now},
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&rules).Error
}
