package taskhandler

import (
	"fmt"
	"pod2/db/dao/basedao"
	"pod2/global"
	"pod2/log"
	"sync"
	"time"
)

var (
	MidwareHeartbeatMap sync.Map
	DeviceHeartbeatMap  sync.Map
)

// 监控MidwareHeartbeat
func MonitorHeartbeat() {
	// 加了这个恢复后，虽然系统不会宕机，但这个函数就用不了了
	//defer func() { // 防止断电后，表锁住套牢
	//	if err := recover(); err != nil {
	//		log.Logger.Errorf("MonitorHeartbeat the err: %v", err)
	//	}
	//}()

	allRollerID, _ := basedao.NewRollerDao().GetAllRollerID()
	for _, rollerID := range allRollerID {
		MidwareHeartbeatMap.Store(fmt.Sprintf("01%v", rollerID), time.Now())
	}

	allBufferID, _ := basedao.NewBufferDao().GetAllBufferID()
	for _, bufferID := range allBufferID {
		MidwareHeartbeatMap.Store(fmt.Sprintf("02%v", bufferID), time.Now())
	}

	allLifterID, _ := basedao.NewLifterDao().GetAllLifterID()
	for _, LifterID := range allLifterID {
		MidwareHeartbeatMap.Store(fmt.Sprintf("03%v", LifterID), time.Now())
	}

	for {
		MidwareHeartbeatMap.Range(func(key, value interface{}) bool {
			deviceTypeAndName := key.(string)
			lastTime := value.(time.Time)

			if time.Since(lastTime) > 30*time.Second { // 如果 现在 - 上次 的心跳时间超过30秒，则认为服务实例掉线
				var deviceType string
				var deviceID string
				if len(deviceTypeAndName) == 4 {
					// 更新对应设备类型的数据库状态
					deviceType = deviceTypeAndName[:2]
					deviceID = deviceTypeAndName[2:4]
				}

				switch deviceType {
				case "01":
					roller, err := basedao.NewRollerDao().GetRollerByRollerID(deviceID)
					if err != nil {
						log.Logger.Errorf("1.During the heartbeat detection:GetRollerByRollerIP error: %v", err)
					}

					if roller.MidWareNetStatus != global.Offline {
						roller.MidWareNetStatus = global.Offline
						if err = basedao.NewRollerDao().UpdateRollerTODB(roller); err != nil {
							log.Logger.Errorf("2.During the heartbeat detection:UpdateRollerTODB error: %v", err)
						}
					}
				case "02":
					buffer, err := basedao.NewBufferDao().GetBufferByBufferID(deviceID)
					if err != nil {
						log.Logger.Errorf("1.During the heartbeat detection:GetBufferByBufferID error: %v", err)
					}

					if buffer.MidWareNetStatus != global.Offline {
						buffer.MidWareNetStatus = global.Offline
						if err = basedao.NewBufferDao().UpdateBufferStatus(buffer); err != nil {
							log.Logger.Errorf("2.During the heartbeat detection:UpdateBufferStatus error: %v", err)
						}
					}
				case "03":
					lifter, err := basedao.NewLifterDao().GetLifterByLifterID(deviceID)
					if err != nil {
						log.Logger.Errorf("1.During the heartbeat detection:GetLifterByLifterID error: %v", err)
					}

					if lifter.MidWareNetStatus != global.Offline {
						lifter.MidWareNetStatus = global.Offline
						if err = basedao.NewLifterDao().UpdateLifterStatusByLifterID(lifter); err != nil {
							log.Logger.Errorf("2.During the heartbeat detection:UpdateLifterStatus error: %v", err)
						}
					}
				}

			}

			return true
		})

		// 等待一段时间后再次检查
		time.Sleep(10 * time.Second)
	}
}

// 监控DeviceHeartbeat
func MonitorDeviceHeartbeat() {
	// 加了这个恢复后，虽然系统不会宕机，但这个函数就用不了了
	//defer func() { // 防止断电后，表锁住套牢
	//	if err := recover(); err != nil {
	//		log.Logger.Errorf("MonitorHeartbeat the err: %v", err)
	//	}
	//}()

	allRollerID, _ := basedao.NewRollerDao().GetAllRollerID()
	for _, rollerID := range allRollerID {
		DeviceHeartbeatMap.Store(fmt.Sprintf("01%v", rollerID), time.Now())
	}

	allBufferID, _ := basedao.NewBufferDao().GetAllBufferID()
	for _, bufferID := range allBufferID {
		DeviceHeartbeatMap.Store(fmt.Sprintf("02%v", bufferID), time.Now())
	}

	allLifterID, _ := basedao.NewLifterDao().GetAllLifterID()
	for _, LifterID := range allLifterID {
		DeviceHeartbeatMap.Store(fmt.Sprintf("03%v", LifterID), time.Now())
	}

	for {
		DeviceHeartbeatMap.Range(func(key, value interface{}) bool {
			deviceTypeAndName := key.(string)
			lastTime := value.(time.Time)

			if time.Since(lastTime) > 30*time.Second { // 如果距离上次心跳超过十五秒，则认为服务实例掉线
				var deviceType string
				var deviceID string
				if len(deviceTypeAndName) == 4 {
					// 更新对应设备类型的数据库状态
					// todo 应该是有变化才更新，不然这里超时，就一直更新没必要啊
					deviceType = deviceTypeAndName[:2]
					deviceID = deviceTypeAndName[2:4]
				}

				switch deviceType {
				case "01":
					roller, err := basedao.NewRollerDao().GetRollerByRollerID(deviceID)
					if err != nil {
						log.Logger.Errorf("1.During the heartbeat detection:GetRollerByRollerIP error: %s", err)
					}

					if roller.PlcNetStatus != global.Offline {
						roller.PlcNetStatus = global.Offline
						if err = basedao.NewRollerDao().UpdateRollerTODB(roller); err != nil {
							log.Logger.Errorf("2.During the heartbeat detection:UpdateRollerTODB error: %s", err)
						}
					}
				case "02":
					buffer, err := basedao.NewBufferDao().GetBufferByBufferID(deviceID)
					if err != nil {
						log.Logger.Errorf("1.During the heartbeat detection:GetBufferByBufferID error: %s", err)
					}

					if buffer.PlcNetStatus != global.Offline {
						buffer.PlcNetStatus = global.Offline
						if err = basedao.NewBufferDao().UpdateBufferStatus(buffer); err != nil {
							log.Logger.Errorf("2.During the heartbeat detection:UpdateBufferStatus error: %s", err)
						}
					}
				case "03":
					lifter, err := basedao.NewLifterDao().GetLifterByLifterID(deviceID)
					if err != nil {
						log.Logger.Errorf("1.During the heartbeat detection:GetLifterByLifterID error: %s", err)
					}

					if lifter.PlcNetStatus != global.Offline {
						lifter.PlcNetStatus = global.Offline
						if err = basedao.NewLifterDao().UpdateLifterStatusByLifterID(lifter); err != nil {
							log.Logger.Errorf("2.During the heartbeat detection:UpdateLifterStatus error: %s", err)
						}
					}
				}
			}

			return true
		})

		// 等待一段时间后再次检查
		time.Sleep(10 * time.Second)
	}
}
