package taskhandler

import (
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/basemodel"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/log"
	"pod2/service/taskfsm"
	"pod2/utils"
	"pod2/utils/errmsg"
	"time"
)

// 获取上料需求，生成上料任务
func GenMainTask(device basemodel.Device) {
	// 判断设备的类型
	switch device.Type {
	case global.Buffer:
		buffer, daoErr := basedao.NewBufferDao().GetBufferByBufferID(device.BindID)
		if daoErr != nil {
			log.Logger.Errorf("GetBufferByBufferID err: %v", daoErr)
		}

		for _, v := range buffer.PortList {
			port, _ := basedao.NewPortDao().GetPortByPortID(v)

			if port.Status == global.CALL && port.LoadType == global.LoadTypeUp && port.LOCK == global.UNLOCK && buffer.UsableStatus == global.Online {
				time.Sleep(5 * time.Second)
			}
		}

		// 创建储存上料口的list
		var loadPortList []basemodel.Port
		var unloadPortList []basemodel.Port

		for _, v := range buffer.PortList {
			port, _ := basedao.NewPortDao().GetPortByPortID(v)

			if port.Status == global.CALL && port.LoadType == global.LoadTypeUp && port.LOCK == global.UNLOCK && buffer.UsableStatus == global.Online {
				loadPortList = append(loadPortList, port)
			} else if port.Status == global.CALL && port.LoadType == global.LoadTypeDown && port.LOCK == global.UNLOCK && buffer.UsableStatus == global.Online {
				unloadPortList = append(unloadPortList, port)
			}
		}

		// 料口没叫料需求，就退出
		if len(loadPortList) <= 0 && len(unloadPortList) <= 0 {
			return
		}

		// 判断buffer 是否能用、是否锁住、是否呼叫任务
		if buffer.EnableStatus == global.ON {
			// 生成上料任务
			for _, loadPort := range loadPortList {
				if err := CreateLoad(loadPort, device.Type, device.BindID); err != nil {
					log.Logger.Errorf("CreateLoad err: %v", err)
				}
			}
			// 生成下料任务
			for _, unloadPort := range unloadPortList {
				if err := CreateUnload(unloadPort, device.Type, device.BindID); err != nil {
					log.Logger.Errorf("CreateUnload err: %v", err)
				}
			}
		}

	case global.Lifter:
		lifter, daoErr := basedao.NewLifterDao().GetLifterByLifterID(device.BindID)
		if daoErr != nil {
			log.Logger.Errorf("GetLifterByLifterID err: %v", daoErr)
		}

		// 创建储存上料口的list
		var loadPortList []basemodel.Port
		var unloadPortList []basemodel.Port

		for _, v := range lifter.PortList {
			port, _ := basedao.NewPortDao().GetPortByPortID(v)

			if port.Status == global.CALL && port.LoadType == global.LoadTypeUp && port.LOCK == global.UNLOCK && lifter.UsableStatus == 1 {
				loadPortList = append(loadPortList, port)
			} else if port.Status == global.CALL && port.LoadType == global.LoadTypeDown && port.LOCK == global.UNLOCK && lifter.UsableStatus == 1 {
				unloadPortList = append(unloadPortList, port)
			}
		}

		// 料口没叫料需求，就退出
		if len(loadPortList) <= 0 && len(unloadPortList) <= 0 {
			return
		}

		// 判断lifter 是否能用、是否锁住、是否呼叫任务
		if lifter.EnableStatus == global.ON {
			// 生成上料任务
			for _, loadPort := range loadPortList {
				if err := CreateLoad(loadPort, device.Type, device.BindID); err != nil {
					log.Logger.Errorf("CreateLoad err: %v", err)
				}
			}

			// 生成下料任务
			for _, unloadPort := range unloadPortList {
				if err := CreateUnload(unloadPort, device.Type, device.BindID); err != nil {
					log.Logger.Errorf("CreateUnload err: %v", err)
				}
			}
		}
	}
}

// CreateLoad 创建上料任务, 更新port的Status与Lock的状态
func CreateLoad(loadPort basemodel.Port, caller string, DeviceID string) error {
	// 判断当前料口任务是否已生成
	if isDuplicate := checkIsDuplicateByPortID(loadPort.PortID); isDuplicate { // 如果已生成raw任务
		if loadPort.LOCK == global.UNLOCK {
			loadPort.LOCK = global.LOCK
			err := basedao.NewPortDao().UpdatePortTODB(loadPort)
			if err != nil {
				log.Logger.Errorf("loadPort = %v, The loadPort task is repeated, update its lockStatus = %v.", loadPort.PortID, global.UNLOCK)
			}
		}

		log.Logger.Warningf("loadPort = %v. The current load port task has been generated and is being executed", loadPort.PortID)
		return nil
	}

	//判断loadPort 是否锁住、是否呼叫任务
	if loadPort.LOCK == global.UNLOCK && loadPort.Status == global.CALL {
		//任务优先级确认: 1普通（一层匹配） 2中等（两层匹配） 3紧急
		var priority = 0
		taskType := global.Feeding
		for _, item := range loadPort.Floors {
			if item.TaskCall == global.TestNg {
				priority = global.PriorityThree
				taskType = global.Feeding
				break
			}

			if item.TaskCall != global.TestNone {
				priority++
			}

		}

		// 生成mainTask
		mainTask := taskmodel.MainTask{
			MainTaskID:  loadPort.LoadType + utils.GenerateID(time.Now()),
			TaskType:    taskType, //上料
			DeviceID:    DeviceID,
			PortID:      loadPort.PortID,
			Priority:    int8(priority),       // 1普通（一层匹配） 2中等（两层匹配） 3紧急（人工处理Ng物料:主要会是在Buffer下料时）
			PortFloor:   global.InitPortFloor, //任务初始时,是未知的
			Floors:      loadPort.Floors,
			Caller:      caller,
			RepeatCount: global.InitRepeatCount,
			CreateTime:  time.Now(),
		}

		//将mainTask存入数据库
		if err := taskdao.NewMaintaskdao().CreateMainTask(taskfsm.NewMainTask(mainTask)); err != nil {
			log.Logger.Errorf("Creating a maintask and storing it into the database failed. err: %v", errmsg.GetErrMsg(errmsg.ErrorCreateUnload))
			return err
		}

		//主任务记录保存成功,修改Port的状态
		loadPort.LOCK = global.LOCK
		if err := basedao.NewPortDao().UpdatePortTODB(loadPort); err != nil {
			log.Logger.Errorf("UpdatePortTODB err: %v", err)
			return err
		}
	}

	return nil
}

// CreateUnload 创建下料任务
func CreateUnload(unloadPort basemodel.Port, caller string, DeviceID string) error {
	// 判断当前料口任务是否已生成
	if isDuplicate := checkIsDuplicateByPortID(unloadPort.PortID); isDuplicate { // 如果已生成raw任务
		if unloadPort.LOCK == global.UNLOCK { // 正常来说，不会执行到这里
			unloadPort.LOCK = global.LOCK // 一生成任务，就上锁
			err := basedao.NewPortDao().UpdatePortTODB(unloadPort)
			if err != nil {
				log.Logger.Errorf("unloadPort = %v, The unloadPort task is repeated, update its lockStatus = %v.", unloadPort.PortID, global.LOCK)
			}
		}

		log.Logger.Warningf("unloadPort = %v. The current unloadPort task has been generated and is being executed", unloadPort.PortID)
		return nil
	}

	//判断unloadPort 是否锁住、是否呼叫任务
	if unloadPort.LOCK == global.UNLOCK && unloadPort.Status == global.CALL {
		// 确认任务优先级
		var priority = 0
		var flagNg = false
		for _, item := range unloadPort.Floors {
			if item.TaskCall == global.TestNg {
				priority = global.PriorityThree
				flagNg = true
				break
			}
			if item.TaskCall != global.TestNone {
				priority++
			}
		}

		// 创建主任务
		var taskType string
		var MainTaskID string
		if flagNg { //如果是Ng物料,则创建Ng任务
			MainTaskID = unloadPort.LoadType + utils.GenerateID(time.Now())
			taskType = global.TestNgTaskDown
		} else {
			MainTaskID = unloadPort.LoadType + utils.GenerateID(time.Now())
			taskType = global.UnFeeding
		}

		mainTask := taskmodel.MainTask{
			MainTaskID:  MainTaskID,
			TaskType:    taskType,
			DeviceID:    DeviceID,
			PortID:      unloadPort.PortID,
			Priority:    int8(priority),       // 1普通（一层匹配） 2中等（两层匹配） 3紧急（人工处理Ng物料:主要会是在Buffer下料时）
			PortFloor:   global.InitPortFloor, //任务初始时,是未知的
			Floors:      unloadPort.Floors,    // 根据当前料口的Floors值决定（它是在Buffer更新时告知的）
			Caller:      caller,
			RepeatCount: global.InitRepeatCount,
			CreateTime:  time.Now(),
		}

		//将mainTask存入数据库
		if err := taskdao.NewMaintaskdao().CreateMainTask(taskfsm.NewMainTask(mainTask)); err != nil {
			log.Logger.Errorf("Creating a maintask and storing it into the database failed. err: %v", errmsg.GetErrMsg(errmsg.ErrorCreateUnload))
			return err
		}

		//主任务记录保存成功,修改Port的状态
		unloadPort.LOCK = global.LOCK //锁住料口
		if err := basedao.NewPortDao().UpdatePortTODB(unloadPort); err != nil {
			log.Logger.Errorf("UpdatePortTODB err: %v", err)
			return err
		}
	}

	return nil
}

// 根据PortID判断检查：是否有已创建未完成的任务（即正在进行的任务）
func checkIsDuplicateByPortID(PortID string) bool {
	mainTaskList, _ := taskdao.NewMaintaskdao().GetMainTasksByPortID(PortID)
	if len(mainTaskList) <= 0 {
		return false // 没重复
	}

	// 遍历mainTask，如果其状态是进行中的状态，则返回true。即该料口已有进行中的任务，不再重复生成
	for _, mainTask := range mainTaskList {
		if mainTask.TaskType == global.TestNgTaskDown && mainTask.Status != global.MainTaskFinished {
			return false // 没重复
		}

		for _, value := range global.MainTaskDoingTaskStatus {
			if mainTask.TaskType != global.TestNgTaskDown && mainTask.Status == value {
				return true // 有重复
			}
		}
	}

	return false
}
