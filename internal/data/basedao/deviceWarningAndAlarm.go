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
	result := deviceWarningAlarmDao.DB.Find(&alarms)
	if result.Error != nil {
		return alarms, result.Error
	}
	return alarms, nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) Create(alarm basemodel.DeviceWarningAlarm) error {
	alarm.CreateTime = time.Now()
	result := deviceWarningAlarmDao.DB.Create(&alarm)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) Update(alarm basemodel.DeviceWarningAlarm) error {
	// 设置更新时间为当前时间，并确保 UpdateTime 字段是指针类型
	currentTime := time.Now()
	alarm.UpdateTime = &currentTime

	// 使用 GORM 的 Model 更新记录
	result := deviceWarningAlarmDao.DB.Model(&alarm).Where("primaryKey = ?", alarm.ID).Updates(alarm)

	// 检查是否有错误
	if result.Error != nil {
		return result.Error
	}
	// 如果更新成功，返回 nil
	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) AddOrNot(alarm basemodel.DeviceWarningAlarm) error {
	// 使用GORM的FirstOrCreate来根据除了ID字段的其他字段查找记录
	result := deviceWarningAlarmDao.DB.Where(alarm).First(&alarm)

	// 如果没有找到对应记录，则插入一条新的记录
	if result.Error != nil {
		// 设置更新时间为当前时间，并确保 UpdateTime 字段是指针类型
		alarm.CreateTime = time.Now()
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 插入新记录
			resultNew := deviceWarningAlarmDao.DB.Create(&alarm)
			if resultNew.Error != nil {
				return resultNew.Error
			}
		} else {
			// 其他错误
			return result.Error
		}
	}
	// 返回nil表示操作成功
	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) GetByDeviceTypeAndID(deviceType string, deviceID string) (*basemodel.DeviceWarningAlarm, error) {
	var alarm basemodel.DeviceWarningAlarm
	// 查询条件：deviceType 和 deviceID
	result := deviceWarningAlarmDao.DB.
		Where("device_type = ? AND device_id = ?", deviceType, deviceID).
		First(&alarm)
	// 如果没有找到记录，返回错误
	if result.Error != nil {
		// 如果是记录未找到，返回 nil 和相应错误
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, repo.ErrNotFound
		}
		return nil, result.Error // 其他查询错误
	}
	// 如果查询成功，返回找到的记录
	return &alarm, nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) GetAllByDeviceTypeAndID(deviceType string, deviceID string) ([]basemodel.DeviceWarningAlarm, error) {
	var alarms []basemodel.DeviceWarningAlarm
	// 查询条件：deviceType 和 deviceID
	result := deviceWarningAlarmDao.DB.
		Where("device_type = ? AND device_id = ?", deviceType, deviceID).
		Find(&alarms)
	// 如果没有找到记录，返回错误
	if result.Error != nil {
		// 如果是查询错误，返回 nil 和相应错误
		return nil, result.Error
	}
	// 如果查询成功，返回找到的所有记录
	return alarms, nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) GetAllByDeviceTypeAndIDAndOther(
	deviceType string, deviceID string, fieldName string, fieldValue interface{}) ([]basemodel.DeviceWarningAlarm, error) {

	var alarms []basemodel.DeviceWarningAlarm
	// 查询条件：deviceType 和 deviceID
	query := deviceWarningAlarmDao.DB.
		Where("device_type = ? AND device_id = ?", deviceType, deviceID)

	// 如果传入了额外的字段名和值，追加到查询条件中
	if fieldName != "" && fieldValue != nil {
		query = query.Where(fmt.Sprintf("%s = ?", fieldName), fieldValue)
	}

	// 执行查询
	result := query.Find(&alarms)

	// 如果没有找到记录，返回错误
	if result.Error != nil {
		// 如果是查询错误，返回 nil 和相应错误
		return nil, result.Error
	}
	// 如果查询成功，返回找到的所有记录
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
	// 使用 GORM 执行动态 SQL 语句
	result := deviceWarningAlarmDao.DB.Exec(sqlQuery, args...)

	// 判断执行结果
	if result.Error != nil {
		return result.Error
	}

	// 返回 nil 表示成功
	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) UpdateWriteWarningCode1ByID(id uint, writeWarningCode1 string) error {
	// 使用 GORM 的 Update 方法来更新记录的 writeWarningCode1 字段
	result := deviceWarningAlarmDao.DB.Model(&basemodel.DeviceWarningAlarm{}).
		Where("primaryKey = ?", id).
		Update("writeWarningCode1", writeWarningCode1)

	// 判断更新结果
	if result.Error != nil {
		return result.Error
	}

	// 返回 nil 表示成功
	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) DeleteByID(id uint) error {
	// 使用 GORM 的 Delete 方法来删除记录
	result := deviceWarningAlarmDao.DB.Model(&basemodel.DeviceWarningAlarm{}).
		Where("primaryKey = ?", id).
		Delete(&basemodel.DeviceWarningAlarm{})

	// 判断删除结果
	if result.Error != nil {
		return result.Error
	}

	// 返回 nil 表示成功
	return nil
}

func (deviceWarningAlarmDao *DeviceWarningAlarmDao) ForceDelete(alarm basemodel.DeviceWarningAlarm) error {
	return deviceWarningAlarmDao.DB.Unscoped().Delete(&alarm).Error
}
