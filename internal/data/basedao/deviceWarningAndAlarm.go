package basedao

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"pod2/internal/biz/repo"
	"pod2/internal/model/basemodel"
)

type DeviceWarningAlarmDao struct {
	*gorm.DB
}

func NewDeviceWarningAlarmDao(database *gorm.DB) *DeviceWarningAlarmDao {
	return &DeviceWarningAlarmDao{database}
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) GetAllAlarms() ([]basemodel.DeviceWarningAlarm, error) {
	var alarms []basemodel.DeviceWarningAlarm
	if err := deviceWarningAlarmDao.DB.Find(&alarms).Error; err != nil {
		return alarms, err
	}

	return alarms, nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) Create(alarm basemodel.DeviceWarningAlarm) error {
	alarm.CreateTime = time.Now()
	if err := deviceWarningAlarmDao.DB.Create(&alarm).Error; err != nil {
		return err
	}

	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) Update(alarm basemodel.DeviceWarningAlarm) error {
	currentTime := time.Now()
	alarm.UpdateTime = &currentTime

	if err := deviceWarningAlarmDao.DB.Model(&alarm).Where("primaryKey = ?", alarm.ID).Updates(alarm).Error; err != nil {
		return err
	}

	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) AddOrNot(alarm basemodel.DeviceWarningAlarm) error {
	if err := deviceWarningAlarmDao.DB.Where(alarm).First(&alarm).Error; err != nil {
		alarm.CreateTime = time.Now()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := deviceWarningAlarmDao.DB.Create(&alarm).Error; err != nil {
				return err
			}
		} else {
			return err
		}
	}

	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) GetByDeviceTypeAndID(deviceType string, deviceID string) (*basemodel.DeviceWarningAlarm, error) {
	var alarm basemodel.DeviceWarningAlarm
	if err := deviceWarningAlarmDao.DB.
		Where("device_type = ? AND device_id = ?", deviceType, deviceID).
		First(&alarm).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repo.ErrNotFound
		}
		return nil, err
	}

	return &alarm, nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) GetAllByDeviceTypeAndID(deviceType string, deviceID string) ([]basemodel.DeviceWarningAlarm, error) {
	var alarms []basemodel.DeviceWarningAlarm
	if err := deviceWarningAlarmDao.DB.
		Where("device_type = ? AND device_id = ?", deviceType, deviceID).
		Find(&alarms).Error; err != nil {
		return nil, err
	}

	return alarms, nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) GetAllByDeviceTypeAndIDAndOther(
	deviceType string, deviceID string, fieldName string, fieldValue interface{}) ([]basemodel.DeviceWarningAlarm, error) {

	var alarms []basemodel.DeviceWarningAlarm
	query := deviceWarningAlarmDao.DB.
		Where("device_type = ? AND device_id = ?", deviceType, deviceID)

	if fieldName != "" && fieldValue != nil {
		query = query.Where(fmt.Sprintf("%s = ?", fieldName), fieldValue)
	}

	if err := query.Find(&alarms).Error; err != nil {
		return nil, err
	}

	return alarms, nil
}

//// 将蛇形命名法转换为驼峰命名法
//func convertToCamelCase(snakeStr string) string {
//	// 将字符串按下划线分割
//	words := strings.Split(snakeStr, "_")
//
//	// 保持第一个单词小写，后续单词首字母大写
//	for i := 1; i < len(words); i++ {
//		words[i] = strings.Title(words[i]) // 首字母大写
//	}
//
//	// 将所有单词连接成一个字符串，得到驼峰命名
//	return strings.Join(words, "")
//}
//
//func (deviceWarningAlarmDao *DeviceWarningAlarmDao) InsertWithSpecificField(alarm *basemodel.DeviceWarningAlarm, fieldName string, fieldValue interface{}) error {
//	// 使用反射获取结构体的值
//	v := reflect.ValueOf(alarm).Elem()
//	camelCaseStr := convertToCamelCase(fieldName)
//
//	// 遍历结构体的所有字段
//	for i := 0; i < v.NumField(); i++ {
//		field := v.Field(i)
//		fieldNameInStruct := v.Type().Field(i).Name
//
//		// 跳过某些字段
//		if fieldNameInStruct == "ID" || fieldNameInStruct == "UpdateTime" || fieldNameInStruct == "DeletedTime" || fieldNameInStruct == "CreateTime" {
//			continue
//		}
//
//		// 如果是传递的字段名，设置为传入的值
//		if fieldNameInStruct == camelCaseStr {
//			// 根据字段类型更新
//			switch field.Kind() {
//			case reflect.String:
//				field.SetString(fieldValue.(string)) // 将 fieldValue 强制转换为字符串
//			case reflect.Int:
//				field.SetInt(int64(fieldValue.(int))) // 如果是整数类型
//			case reflect.Float64:
//				field.SetFloat(fieldValue.(float64)) // 如果是浮点类型
//			case reflect.Struct:
//				if field.Type() == reflect.TypeOf(time.Time{}) {
//					field.Set(reflect.ValueOf(fieldValue)) // 如果是时间类型，设置时间
//				}
//			default:
//				return fmt.Errorf("unsupported field type: %v", field.Kind())
//			}
//		} else {
//			// 只处理字符串类型的字段
//			if field.Kind() == reflect.String {
//				// 如果字段是空字符串，设置为 "0000000000000000"
//				if field.String() == "" {
//					field.SetString("0000000000000000")
//				}
//			}
//		}
//	}
//
//	// 更新 CreateTime 字段为当前时间
//	alarm.CreateTime = time.Now()
//
//	// 插入数据库
//	result := deviceWarningAlarmDao.DB.Create(&alarm)
//	if result.Error != nil {
//		return result.Error
//	}
//	return nil
//}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) UpdateAlarm(sqlQuery string, args ...interface{}) error {
	if err := deviceWarningAlarmDao.DB.Exec(sqlQuery, args...).Error; err != nil {
		return err
	}

	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) UpdateWriteWarningCode1ByID(id uint, writeWarningCode1 string) error {
	if err := deviceWarningAlarmDao.DB.Model(&basemodel.DeviceWarningAlarm{}).
		Where("primaryKey = ?", id).
		Update("writeWarningCode1", writeWarningCode1).Error; err != nil {
		return err
	}

	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) DeleteByID(id uint) error {
	if err := deviceWarningAlarmDao.DB.Model(&basemodel.DeviceWarningAlarm{}).
		Where("primaryKey = ?", id).
		Delete(&basemodel.DeviceWarningAlarm{}).Error; err != nil {
		return err
	}

	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) ForceDelete(alarm basemodel.DeviceWarningAlarm) error {
	if err := deviceWarningAlarmDao.DB.Unscoped().Delete(&alarm).Error; err != nil {
		return err
	}

	return nil
}
