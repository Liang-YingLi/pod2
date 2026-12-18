package sharebountypool

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"sync"
	"time"

	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/basemodel"
	"pod2/internal/model/commonmodel"
	"pod2/internal/model/redismodel"
	"pod2/internal/model/taskmodel"
	podmetrics "pod2/internal/pkg/metrics"
	"pod2/log"
	"pod2/utils/errmsg"
)

const MaxBounty = 100000000.0

var (
	TaskMutex sync.Mutex
)

type nearAgv struct {
	Agv              basemodel.Agv
	DispatchedFloors commonmodel.Floors
	Distance         float64
}

// CheckWorkerPoolStatus 检查校验Worker状态
func (svc *Service) CheckWorkerPoolStatus(worker taskmodel.Worker) taskmodel.Worker {
	agv, _ := svc.agvRepo.GetAgvByAgvID(worker.AgvID)

	//判断载具的类型
	if worker.VehiclesType == global.Roller {
		roller, _ := svc.rollerRepo.GetRollerByRollerID(worker.VehiclesID)

		//主要判断: Worker的状态
		if roller.MidWareNetStatus == global.Online && roller.PlcNetStatus == global.Online && roller.UsableStatus == global.Online && roller.EnableStatus == global.ON {
			if agv.Lock == global.LOCK {
				worker.Status = global.Working
			} else {
				worker.Status = global.Waiting
			}
		} else {
			worker.Status = global.RollerAbnormal
		}

		worker.Floors = roller.Floors
	}
	return worker
}

// GenerateBountyMission 生成赏金任务(即时任务列表):获取数据库中MainTask的状态为Raw的任务加入赏金任务池
func (svc *Service) GenerateBountyMission() {
	TaskMutex.Lock()
	defer TaskMutex.Unlock()

	mainTasks, err := svc.mainTaskRepo.GetMainTaskByStatus(global.Raw)
	if err != nil {
		log.Logger.Errorf("Failed to add tasks with the status of Raw for MainTask in the database to the bounty task pool.")
	}

	if len(mainTasks) <= 0 {
		return
	}

	for _, mainTask := range mainTasks {
		found, err := svc.bountyRepo.IsBountyMissionExistByID(context.Background(), mainTask.MainTaskID)
		if err != nil {
			log.Logger.Errorf("Failed to determine whether there are tasks in the bounty pool based on the main task ID: %v", err)
		}

		//判断当前任务是否过期并且还未加入赏金任务池
		if !found {
			bountyTask := redismodel.BountyMission{
				MainTaskID: mainTask.MainTaskID,
				TaskType:   mainTask.TaskType,
				Priority:   mainTask.Priority,
				PortID:     mainTask.PortID,
				Caller:     mainTask.Caller,
				Floors:     mainTask.Floors,
				//InitBounty: initBounty,
				InitBounty: 1,
				CreateTime: mainTask.CreateTime,
			}

			if err := svc.bountyRepo.SaveBountyMission(context.Background(), bountyTask); err != nil {
				log.Logger.Errorf("Failed to save the task: %v", err)
			}

		}
	}
}

func (svc *Service) ClearBountyPool() {
	if err := svc.bountyRepo.ClearAllBountyMissions(context.Background()); err != nil {
		log.Logger.Errorf("Error clearing bounty missions: %v", err)
	}
}

// WorkerFindTask Worker主动寻找任务并执行: 合理的做法是为每一个Worker开启独立的线程，但是当时候Worker数量过多时，开启多个线程会占用大量资源，所以这里采用单线程
func (svc *Service) WorkerFindTask() {
	svc.UpdateWorkerPoolStatus()

	go func() {
		for {
			start := time.Now()
			BountyPoolByRedis, err := svc.bountyRepo.GetAllBountyMissions(context.Background())
			if err != nil {
				log.Logger.Errorf("Failed to obtain the task: %v", err)
			}

			for _, bountyTask := range BountyPoolByRedis {
				svc.MainTaskSearchWorker(bountyTask)
			}

			podmetrics.ObserveJob("WorkerFindTask", start, err == nil)
			time.Sleep(1 * time.Second)
		}
	}()
}

// 赏金任务找最合适的一个worker【一任务 : 多worker】
func (svc *Service) MainTaskSearchWorker(bountyTask redismodel.BountyMission) {
	TaskMutex.Lock()
	defer TaskMutex.Unlock()
	var err error

	//检查该任务是否异常
	exists, err := svc.mainTaskRepo.CheckMainTaskExistByID(bountyTask.MainTaskID)
	if err != nil {
		log.Logger.Errorf("An error occurred while checking whether the task was abnormal: %v", err)
		return
	}
	if !exists {
		// 如果任务不存在，执行相应的操作
		if err = svc.bountyRepo.DeleteBountyMission(context.Background(), bountyTask.MainTaskID); err != nil {
			log.Logger.Errorf("Failed to delete bounty task: %v", err)
		}
		return
	}

	// 挑选agv：附近区域最近的、可被调度的
	nearAgvList, farAgvList, err := svc.nearStayPointAgv(bountyTask)
	if err != nil {
		log.Logger.Errorf("err: %v", err)
		return
	}

	// 初始化值，找到最近距离的agv
	var nearestAgv nearAgv
	var twoFloorAgv []nearAgv
	var minDistance float64 = 10000

	if len(nearAgvList) > 0 { // 从最近区域中，挑agv：如果能派双层，优先派最近距离的双层的agv。不能就挑最近的agv
		log.Logger.Infof("There is an optimal area agv bountyTask = %v, nearAgvList = %+v", bountyTask, nearAgvList)

		for _, nearAgvObj := range nearAgvList {
			if len(nearAgvObj.DispatchedFloors) == 2 {
				twoFloorAgv = append(twoFloorAgv, nearAgvObj)
			}
		}

		if len(twoFloorAgv) > 0 { // 如果能派双层，优先派最近距离的双层的agv
			for _, twoFloorNearAgvObj := range twoFloorAgv {
				if twoFloorNearAgvObj.Distance < minDistance {
					minDistance = twoFloorNearAgvObj.Distance
					nearestAgv = twoFloorNearAgvObj
				}
			}
		} else { // 不能派双层，就从剩下的挑最近的agv
			for _, nearAgvObj := range nearAgvList {
				if nearAgvObj.Distance < minDistance {
					minDistance = nearAgvObj.Distance
					nearestAgv = nearAgvObj
				}
			}
		}

	} else { // 如果附近区域没有agv，从其他区域挑最近的agv。 如果能派双层，优先派最近距离的双层的agv。不能就挑最近的agv
		if len(farAgvList) <= 0 { // 如果其他区域也没可调度的agv，就退出，等worker空闲
			return
		}
		log.Logger.Infof("There is no optimal area. Only AGVs in other areas can be called upon agvbountyTask = %v, farAgvList = %+v", bountyTask, farAgvList)

		for _, farAgvObj := range farAgvList {
			if len(farAgvObj.DispatchedFloors) == 2 {
				twoFloorAgv = append(twoFloorAgv, farAgvObj)
			}
		}

		if len(twoFloorAgv) > 0 { // 如果能派双层，优先派最近距离的双层的agv
			for _, twoFloorNearAgvObj := range twoFloorAgv {
				if twoFloorNearAgvObj.Distance < minDistance {
					minDistance = twoFloorNearAgvObj.Distance
					nearestAgv = twoFloorNearAgvObj
				}
			}
		} else { // 不能派双层，就从剩下的挑最近的agv
			for _, farAgvObj := range farAgvList {
				if farAgvObj.Distance < minDistance {
					minDistance = farAgvObj.Distance
					nearestAgv = farAgvObj
				}
			}
		}

	}

	// 再判断是否在线。怕经过这么久计算，结果分配时，不在线就麻烦了
	// 到这里nearestAgv肯定有值，没值的情况都return了
	worker, _ := svc.workerRepo.GetWorkerByWorkerID(nearestAgv.Agv.AgvID)
	roller, _ := svc.rollerRepo.GetRollerByRollerID(worker.VehiclesID)
	agv, _ := svc.agvRepo.GetAgvByAgvID(worker.AgvID)

	if roller.UsableStatus != global.Online || roller.EnableStatus != 1 || agv.Lock == global.ON {
		return
	}
	if worker.Status != global.Waiting {
		return
	}

	flag := svc.agvCallTask(bountyTask, worker, nearestAgv.DispatchedFloors)

	// 4.1 Worker分配给任务执行失败，重置task，事务回滚
	mianTask, _ := svc.mainTaskRepo.GetMainTaskByID(bountyTask.MainTaskID)
	if !flag {
		log.Logger.Errorf("Worker looking for task execution agvCallTask failed!\n")

		if mianTask.PortFloor == global.InitPortFloor {
			//说明这个任务的与Worker的匹配出现了异常,Worker与task的不匹配,Worker与task的匹配逻辑出错！
			return
		}

		if res, fireErr := svc.taskFSM.FireMain(context.Background(), bountyTask.MainTaskID, taskfsm.EvDispatchRollback, nil); fireErr != nil {
			log.Logger.Errorf("Worker assigned to task execution failed, reset task | Error:%v \n", fireErr)
		} else if !res.Applied {
			log.Logger.Warnf("Worker assigned to task execution failed, rollback ignored: %+v", res)
		}

		worker.Status = global.Waiting
		if errMsg := svc.workerRepo.UpdateWorker(worker); errMsg != nil {
			log.Logger.Errorf(errmsg.GetErrMsg(errmsg.ErrorUpdateDB)+"|  WorkerFindTask Error :%s\n", errMsg.Error())
			return
		}

		var agvObj basemodel.Agv
		agvObj.AgvID = worker.AgvID
		agvObj.Lock = global.UNLOCK
		if err = svc.agvRepo.UpdateAgvStatus(agvObj); err != nil {
			log.Logger.Errorf(errmsg.GetErrMsg(errmsg.ErrorUpdateDB)+"|WorkerFindTask Error :%v \n", err)
			return
		}

		return
	}

	if err = svc.bountyRepo.DeleteBountyMission(context.Background(), bountyTask.MainTaskID); err != nil {
		log.Logger.Errorf("Failed to delete bounty task")
	}

	BountyPoolByRedisIsDel, _ := svc.bountyRepo.GetAllBountyMissions(context.Background())
	byte2, _ := json.Marshal(BountyPoolByRedisIsDel)

	log.Logger.Infof("The deleted value of BountyPool after the task assigned to the Worker is completed:" + string(byte2) + "\n")
}

// calAgvDistance 计算AGV和Port之间的距离
func (svc *Service) calAgvDistance(bountyTask redismodel.BountyMission, agvID string) (float64, error) {
	// 根据料口位置ID和AGV位置ID，获取各自的位置坐标
	portObj, err := svc.portRepo.GetPortByPortID(bountyTask.PortID)
	if err != nil {
		return 10000, fmt.Errorf("PortDao.GetPortByPortID err: %v", err)
	}
	agvObj, err := svc.agvRepo.GetAgvByAgvID(agvID)
	if err != nil {
		return 10000, fmt.Errorf("AgvDao.GetAgvByAgvID err: %v", err)
	}

	// 定义正则表达式，匹配地码值是否符合规范：1到6位是数值，7到8位是英文字母，9到14是数值		123456DD123456
	re := regexp.MustCompile(`^\d{6}[A-Za-z]{2}\d{6}$`)
	if !(re.MatchString(portObj.PortLocation) && re.MatchString(agvObj.CurrentPosition)) {
		mainTask, _ := svc.mainTaskRepo.GetMainTaskByID(bountyTask.MainTaskID)
		mainTask.CancelReason = fmt.Sprintf("地码格式错误: portObj.PortLocation = %v or agvObj.CurrentPosition = %v", portObj.PortLocation, agvObj.CurrentPosition)
		_ = svc.mainTaskRepo.UpdateMainTaskTODB(mainTask)

		return 10000, fmt.Errorf("position value illegal: portObj.LocationID = %v, agvObj.CurrentPosition = %v", portObj.PortLocation, agvObj.CurrentPosition)
	}

	// 转换为带小数点的数值，否者不带小数点的话，偏值影响太大
	agvStrX := agvObj.CurrentPosition[:6]
	agvStrY := agvObj.CurrentPosition[8:]
	portStrX := portObj.PortLocation[:6]
	portStrY := portObj.PortLocation[8:]
	agvFloatStrX := agvStrX[:3] + "." + agvStrX[3:]
	agvFloatStrY := agvStrY[:3] + "." + agvStrY[3:]
	portFloatStrX := portStrX[:3] + "." + portStrX[3:]
	portFloatStrY := portStrY[:3] + "." + portStrY[3:]

	agvX, _ := strconv.ParseFloat(agvFloatStrX, 64)
	agvY, _ := strconv.ParseFloat(agvFloatStrY, 64)
	portX, _ := strconv.ParseFloat(portFloatStrX, 64)
	portY, _ := strconv.ParseFloat(portFloatStrY, 64)

	distance := math.Sqrt(math.Pow(agvX-portX, 2) + math.Pow(agvY-portY, 2))
	return distance, nil
}

// 根据分配好的Worker和赏金池中的任务更新MainTask
func (svc *Service) agvCallTask(task redismodel.BountyMission, worker taskmodel.Worker, executeFloors commonmodel.Floors) bool {
	var portFloor int8
	if len(executeFloors) == 1 {
		i, err1 := strconv.Atoi(executeFloors[0].Floor)
		if err1 != nil {
			log.Logger.Errorf("Conversion failed: %s\n", err1.Error())
			return false
		}
		portFloor = int8(i)
	} else if len(executeFloors) == 2 {
		portFloor = int8(len(executeFloors) + 1) //全部
	} else {
		portFloor = int8(global.InitPortFloor)
		log.Logger.Errorf("An exception occurred when the Worker was searching for tasks: The value of the ExecuteFloors of the task found by the Worker was abnormal. Restore the PortFloor of the main task to its initial value.%v!\n", portFloor)
		return false
	}

	res, err := svc.taskFSM.FireMain(context.Background(), task.MainTaskID, taskfsm.EvDispatch, map[string]interface{}{
		"agv_id":         worker.AgvID,
		"roller_id":      worker.VehiclesID,
		"port_floor":     portFloor,
		"execute_floors": executeFloors,
		"bounty_count":   task.InitBounty,
	})
	if err != nil {
		log.Logger.Errorf("Maintaskdao.UpdateMainTaskTODB err: %v", err)
		return false
	}
	if !res.Applied {
		log.Logger.Errorf("assign worker ignored for main task %s: %+v", task.MainTaskID, res)
		return false
	}

	worker.Status = global.Working
	if errMsg := svc.workerRepo.UpdateWorker(worker); errMsg != nil {
		log.Logger.Errorf("WorkerDao.UpdateWorker err: %v", errMsg)
		return false
	}

	var agvObj basemodel.Agv
	agvObj.AgvID = worker.AgvID
	agvObj.Lock = global.LOCK
	if errMsg := svc.agvRepo.UpdateAgvStatus(agvObj); errMsg != nil {
		log.Logger.Errorf("AgvDao.UpdateAgvStatus err: %v", errMsg)
		return false
	}

	return true
}

// UpdateWorkerPoolStatus 更新数据库中全部Worker的状态
func (svc *Service) UpdateWorkerPoolStatus() {
	go func() {
		allWorker, err := svc.workerRepo.GetAllWorker()
		if err != nil {
			log.Logger.Errorf("GetAllWorker err: %v \n", err)
		}

		//获取每个Scenario中的Worker
		for _, work := range allWorker {
			statusChangeWorker := svc.CheckWorkerPoolStatus(work)

			if err = svc.workerRepo.UpdateWorker(statusChangeWorker); err != nil {
				log.Logger.Errorf("%v | shareBountyPool Error: %v \n", errmsg.GetErrMsg(errmsg.ErrorUpdateDB), err)
			}
		}
	}()
}

// FindCommon 找到两个结构体数组中相同的结构体
func (svc *Service) FindCommon(arr1, arr2 []commonmodel.FloorStatus) []commonmodel.FloorStatus {
	// 将 arr1 转换为一个 map，用于快速查找
	floorSet := make(map[commonmodel.FloorStatus]struct{})
	for _, p := range arr1 {
		floorSet[p] = struct{}{}
	}

	var commonFloorStatus []commonmodel.FloorStatus
	for _, cp := range arr2 {
		if _, exists := floorSet[cp]; exists {
			commonFloorStatus = append(commonFloorStatus, cp)
		}
	}

	return commonFloorStatus
}

type FloorKey struct {
	Floor    string
	TaskCall string
}

func (svc *Service) FindCommon2(arr1, arr2 []commonmodel.FloorStatus) []commonmodel.FloorStatus {
	// 使用 FloorKey 作为 map 的键，用于快速查找
	floorSet := make(map[FloorKey]struct{})
	floorSetAll := make(map[commonmodel.FloorStatus]struct{})
	var flag = 0
	// 将 arr1 转换为 map，只比较 Floor 和 TaskCall 字段
	for _, p := range arr1 {
		if p.MaterialType == global.MaterialNone {
			floorSet[FloorKey{Floor: p.Floor, TaskCall: p.TaskCall}] = struct{}{}
		} else {
			flag = 1
			floorSetAll[p] = struct{}{}
		}
	}

	var commonFloorStatus []commonmodel.FloorStatus
	// 遍历 arr2，检查是否存在相同的 Floor 和 TaskCall
	for _, cp := range arr2 {
		if flag == 0 {
			if _, exists := floorSet[FloorKey{Floor: cp.Floor, TaskCall: cp.TaskCall}]; exists {
				commonFloorStatus = append(commonFloorStatus, cp)
			}
		} else {
			if _, exists := floorSetAll[cp]; exists {
				commonFloorStatus = append(commonFloorStatus, cp)
			}
		}
	}

	return commonFloorStatus
}

// 任务类型、物料类型都要有限制
// 本质是为了防止业务流程卡死：如果所有worker都去等着去buffer入料，那lifter有入料需求就无法分配worker了
func (svc *Service) isCanBeDoneForTaskTypeAndMaterialType(bountyTask redismodel.BountyMission, worker taskmodel.Worker, dispatchedFloors commonmodel.Floors, waitRollerList []basemodel.Roller) bool {
	var bufferVulcanNum, bufferUmbrielNum int8 // waitTest状态的Vulcan、Umbriel
	var lifterVulcanNum, lifterUmbrielNum int8 // testOk+testNg状态的Vulcan、Umbriel
	var rollerAllVulcanNum, rollerAllUmbrielNum int8

	workerList, _ := svc.workerRepo.GetAllWorker()
	for _, worker := range workerList {
		for _, floors := range worker.Floors {
			if floors.TaskCall == global.TestOk || floors.TaskCall == global.TestNg {
				if floors.MaterialType == global.MaterialVulcan {
					bufferVulcanNum++
				}
				if floors.MaterialType == global.MaterialUmbriel {
					bufferUmbrielNum++
				}
			}

			if floors.TaskCall == global.WaitTest {
				if floors.MaterialType == global.MaterialVulcan {
					lifterVulcanNum++
				}
				if floors.MaterialType == global.MaterialUmbriel {
					lifterUmbrielNum++
				}
			}
		}
	}

	// 任务类型限制
	// (1) 限制 1.从lifter、buffer下料任务的数量  2.从lifter、buffer下料物料类型的数量
	// (2)不限制给lifter、buffer上料任务的数量。因为roller有料，只希望能尽快把料送出去，不留在roller上
	roller, _ := svc.rollerRepo.GetRollerByRollerID(worker.VehiclesID)
	if bountyTask.TaskType == global.UnFeeding || bountyTask.TaskType == global.TestNgTaskDown {
		if bountyTask.Caller == global.Buffer {
			if bufferVulcanNum >= roller.BufferDownVulcanTaskLimitNum {
				mainTask, _ := svc.mainTaskRepo.GetMainTaskByID(bountyTask.MainTaskID)
				mainTask.CancelReason = "超出可接buffer的Vulcan任务数量限制"
				_ = svc.mainTaskRepo.UpdateMainTaskTODB(mainTask)

				return false
			}
			if bufferUmbrielNum >= roller.BufferDownUmbrielTaskLimitNum {
				mainTask, _ := svc.mainTaskRepo.GetMainTaskByID(bountyTask.MainTaskID)
				mainTask.CancelReason = "超出可接buffer的Umbriel任务数量限制"
				_ = svc.mainTaskRepo.UpdateMainTaskTODB(mainTask)

				return false
			}
		}

		if bountyTask.Caller == global.Lifter {
			// waitTestNum数量>=LifterDownTaskNum数量限制就不能再接了
			if lifterVulcanNum >= roller.LifterDownVulcanTaskLimitNum {
				mainTask, _ := svc.mainTaskRepo.GetMainTaskByID(bountyTask.MainTaskID)
				mainTask.CancelReason = "超出可接lifter的Vulcan任务数量限制"
				_ = svc.mainTaskRepo.UpdateMainTaskTODB(mainTask)

				return false
			}
			if lifterUmbrielNum >= roller.LifterDownUmbrielTaskLimitNum {
				mainTask, _ := svc.mainTaskRepo.GetMainTaskByID(bountyTask.MainTaskID)
				mainTask.CancelReason = "超出可接lifter的Umbriel任务数量限制"
				_ = svc.mainTaskRepo.UpdateMainTaskTODB(mainTask)

				return false
			}
		}
	}

	// (1)物料类型限制。agv同一时刻只能做一种物料类型，由前端控制  1：仅做Vulcan 2：仅做Umbriel
	// (2)如果可用的roller中，没有能接该物料类型的，主任务打个标记提示
	for _, waitRoller := range waitRollerList { // 统计可用的roller中，可做Vulcan、Umbriel物料类型的数量
		if waitRoller.MaterialTypeLimit == 1 {
			rollerAllVulcanNum++
		}

		if waitRoller.MaterialTypeLimit == 2 {
			rollerAllUmbrielNum++
		}
	}

	var materialType int8
	for _, dispatchedFloor := range dispatchedFloors {
		if dispatchedFloor.MaterialType == global.MaterialVulcan {
			if rollerAllVulcanNum == 0 { // nil值为0
				mainTask, _ := svc.mainTaskRepo.GetMainTaskByID(bountyTask.MainTaskID)
				mainTask.CancelReason = fmt.Sprintf("可用的roller都不能接%v", dispatchedFloor.MaterialType)
				_ = svc.mainTaskRepo.UpdateMainTaskTODB(mainTask)
			}

			materialType = 1
			break
		}
		if dispatchedFloor.MaterialType == global.MaterialUmbriel {
			if rollerAllUmbrielNum == 0 { // nil值为0
				mainTask, _ := svc.mainTaskRepo.GetMainTaskByID(bountyTask.MainTaskID)
				mainTask.CancelReason = fmt.Sprintf("可用的roller都不能接%v", dispatchedFloor.MaterialType)
				_ = svc.mainTaskRepo.UpdateMainTaskTODB(mainTask)
			}

			materialType = 2
			break
		}
	}

	return materialType == roller.MaterialTypeLimit // 如果物料等于限制的类型，返回ture。否则返回false
}

// 用agv当前位置、port位置，计算距离行不通
// 因为只是worker找任务，不是"任务找worker"、"worker找任务"交叉计算的。就算用上距离，最后算出来的worker也有可能是最远的
// 目前方案：从最近的暂驻区找worker，找到就分配，找不到就从其他暂驻区随机找
func (svc *Service) nearStayPointAgv(bountyTask redismodel.BountyMission) ([]nearAgv, []nearAgv, error) {
	var nearAgvList []nearAgv
	var farAgvList []nearAgv
	var waitAgvList []basemodel.Agv
	var waitRollerList []basemodel.Roller

	// 校验：是否有叫料
	var bountyTaskNeedFloors commonmodel.Floors
	for _, floor := range bountyTask.Floors {
		if floor.TaskCall != global.TestNone {
			bountyTaskNeedFloors = append(bountyTaskNeedFloors, floor)
		}
	}
	if len(bountyTaskNeedFloors) == 0 {
		return nil, nil, fmt.Errorf("mainTask no call err: %+v", bountyTask)
	}

	// 挑选worker：启用，和wait状态的
	agvList, _ := svc.agvRepo.GetAllAgv()
	for _, agv := range agvList {
		// 空闲能用的agv，才能放入list
		worker, _ := svc.workerRepo.GetWorkerByWorkerID(agv.AgvID)
		roller, _ := svc.rollerRepo.GetRollerByRollerID(worker.VehiclesID)
		if roller.UsableStatus != global.Online || roller.EnableStatus != 1 || agv.Lock == global.ON {
			continue
		}
		if worker.Status != global.Waiting {
			continue
		}

		waitAgvList = append(waitAgvList, agv)
		waitRollerList = append(waitRollerList, roller)
	}

	if bountyTask.TaskType == global.Feeding {
		if bountyTask.Caller == global.Lifter {
			for _, waitAgv := range waitAgvList {
				var dispatchedFloors commonmodel.Floors
				worker, _ := svc.workerRepo.GetWorkerByWorkerID(waitAgv.AgvID)

				// dispatchedFloors为0，即匹配不到的就不要该worker了，不符合任务类型
				if dispatchedFloors = svc.FindCommon2(bountyTaskNeedFloors, worker.Floors); len(dispatchedFloors) == 0 {
					continue
				}

				// 判断是否在可允许的任务类型数量、物料类型数量范围内
				isCan := svc.isCanBeDoneForTaskTypeAndMaterialType(bountyTask, worker, dispatchedFloors, waitRollerList)
				if !isCan {
					continue
				}

				// 能走到这里就代表任务类型符合
				// 计算距离
				distance, err := svc.calAgvDistance(bountyTask, waitAgv.AgvID)
				if err != nil {
					log.Logger.Errorf("err: %v", err)
					continue
				}

				// 判断：是否在暂驻区B
				if waitAgv.CurrentPosition == waitAgv.StayPointB {
					nearAgvList = append(nearAgvList, nearAgv{Agv: waitAgv, Distance: distance, DispatchedFloors: dispatchedFloors})
				} else {
					farAgvList = append(farAgvList, nearAgv{Agv: waitAgv, Distance: distance, DispatchedFloors: dispatchedFloors})
				}
			}

			return nearAgvList, farAgvList, nil
		}

		if bountyTask.Caller == global.Buffer {
			for _, waitAgv := range waitAgvList {
				var dispatchedFloors commonmodel.Floors
				worker, _ := svc.workerRepo.GetWorkerByWorkerID(waitAgv.AgvID)

				// dispatchedFloors为0，即匹配不到的就不要该worker了，不符合任务类型
				if dispatchedFloors = svc.FindCommon(bountyTaskNeedFloors, worker.Floors); len(dispatchedFloors) == 0 {
					continue
				}

				// 判断是否在可允许的任务类型数量、物料类型数量范围内
				isCan := svc.isCanBeDoneForTaskTypeAndMaterialType(bountyTask, worker, dispatchedFloors, waitRollerList)
				if !isCan {
					continue
				}

				// 能走到这里就代表任务类型符合
				// 计算距离
				distance, err := svc.calAgvDistance(bountyTask, waitAgv.AgvID)
				if err != nil {
					log.Logger.Errorf("err: %v", err)
					continue
				}

				// 判断：是否在暂驻区A
				if waitAgv.CurrentPosition == waitAgv.StayPointA {
					nearAgvList = append(nearAgvList, nearAgv{Agv: waitAgv, Distance: distance, DispatchedFloors: dispatchedFloors})
				} else {
					farAgvList = append(farAgvList, nearAgv{Agv: waitAgv, Distance: distance, DispatchedFloors: dispatchedFloors})
				}
			}

			return nearAgvList, farAgvList, nil
		}
	}

	if bountyTask.TaskType == global.UnFeeding {
		if bountyTask.Caller == global.Lifter {
			for _, waitAgv := range waitAgvList {
				var dispatchedFloors commonmodel.Floors
				worker, _ := svc.workerRepo.GetWorkerByWorkerID(waitAgv.AgvID)

				// 记录Worker空层的数量
				var workerEmptyFloors commonmodel.Floors
				for _, floor := range worker.Floors {
					if floor.TaskCall == global.TestNone {
						workerEmptyFloors = append(workerEmptyFloors, floor)
					}
				}
				if len(workerEmptyFloors) == 0 { // worker没空层，就跳出挑下一辆
					continue
				}

				// 用workerEmptyFloors空层的层数，直接交集taskFloor，层数对应上了，就证明可做【和上料不同】
				for _, taskFloor := range bountyTaskNeedFloors {
					for _, workerEmptyFloor := range workerEmptyFloors {
						if taskFloor.Floor == workerEmptyFloor.Floor && taskFloor.TaskCall != global.TestNg {
							dispatchedFloors = append(dispatchedFloors, taskFloor)
						}
					}
				}
				// 不用判断dispatchedFloors == 0了，外边已经做了。这dispatchedFloors肯定不为0

				// 判断是否在可允许的任务类型数量、物料类型数量范围内
				isCan := svc.isCanBeDoneForTaskTypeAndMaterialType(bountyTask, worker, dispatchedFloors, waitRollerList)
				if !isCan {
					continue
				}

				// 计算距离
				distance, err := svc.calAgvDistance(bountyTask, waitAgv.AgvID)
				if err != nil {
					log.Logger.Errorf("err: %v", err)
					continue
				}

				// lifter要下料，直接从那6个agv找，且要在暂驻区C		【就这个lifter下料比较特殊】
				for _, agvForStayPointC := range global.AgvForStayPointC {
					if waitAgv.CurrentPosition == waitAgv.StayPointC && waitAgv.AgvID == agvForStayPointC {
						nearAgvList = append(nearAgvList, nearAgv{Agv: waitAgv, Distance: distance, DispatchedFloors: dispatchedFloors})
					} else {
						farAgvList = append(farAgvList, nearAgv{Agv: waitAgv, Distance: distance, DispatchedFloors: dispatchedFloors})
					}
				}

			}

			return nearAgvList, farAgvList, nil
		}

		if bountyTask.Caller == global.Buffer {
			for _, waitAgv := range waitAgvList {
				var dispatchedFloors commonmodel.Floors
				worker, _ := svc.workerRepo.GetWorkerByWorkerID(waitAgv.AgvID)

				//记录Worker空层的数量
				var workerEmptyFloors commonmodel.Floors
				for _, floor := range worker.Floors {
					if floor.TaskCall == global.TestNone {
						workerEmptyFloors = append(workerEmptyFloors, floor)
					}
				}
				if len(workerEmptyFloors) == 0 { // worker没空层，就跳出挑下一辆
					continue
				}

				// 用workerEmptyFloors空层的层数，直接交taskFloor，层数对应上了，就证明可做【和上料不同】
				// 不用判断dispatchedFloors == 0了，外边已经做了。这dispatchedFloors肯定不为0
				for _, taskFloor := range bountyTaskNeedFloors {
					for _, workerEmptyFloor := range workerEmptyFloors {
						if taskFloor.Floor == workerEmptyFloor.Floor && taskFloor.TaskCall != global.TestNg {
							dispatchedFloors = append(dispatchedFloors, taskFloor)
						}
					}
				}

				// 判断是否在可允许的任务类型数量、物料类型数量范围内
				isCan := svc.isCanBeDoneForTaskTypeAndMaterialType(bountyTask, worker, dispatchedFloors, waitRollerList)
				if !isCan {
					continue
				}

				// 计算距离
				distance, err := svc.calAgvDistance(bountyTask, waitAgv.AgvID)
				if err != nil {
					log.Logger.Errorf("err: %v", err)
					continue
				}

				// buffer要下料，从暂驻区A找
				if waitAgv.CurrentPosition == waitAgv.StayPointA {
					nearAgvList = append(nearAgvList, nearAgv{Agv: waitAgv, Distance: distance, DispatchedFloors: dispatchedFloors})
				} else {
					farAgvList = append(farAgvList, nearAgv{Agv: waitAgv, Distance: distance, DispatchedFloors: dispatchedFloors})
				}
			}

			return nearAgvList, farAgvList, nil
		}
	}

	if bountyTask.TaskType == global.TestNgTaskDown {
		for _, waitAgv := range waitAgvList {
			var dispatchedFloors commonmodel.Floors
			worker, _ := svc.workerRepo.GetWorkerByWorkerID(waitAgv.AgvID)

			//记录Worker空层的数量
			var workerEmptyFloors commonmodel.Floors
			for _, floor := range worker.Floors {
				if floor.TaskCall == global.TestNone {
					workerEmptyFloors = append(workerEmptyFloors, floor)
				}
			}
			if len(workerEmptyFloors) != 2 { // 派两层都是空的roller。假如原本下层有料，那人工修完切在线，会不知道下层料去哪里
				continue
			}

			// 现场需求：最多做2单ng任务
			ngMainTaskList, err := svc.mainTaskRepo.GetByTaskTypeAndStatus(global.TestNgTaskDown, global.MainTaskFinished, global.Failed)
			if err != nil {
				log.Logger.Errorf("Maintaskdao.GetByTaskTypeAndStatus err: %v", err)
			}
			if len(ngMainTaskList) >= 3 {
				continue
			}

			// 用workerEmptyFloors空层的层数，直接交taskFloor，层数对应上了，就证明可做【和上料不同】
			// 不用判断dispatchedFloors == 0了，外边已经做了。这dispatchedFloors肯定不为0
			for _, taskFloor := range bountyTaskNeedFloors {
				for _, workerEmptyFloor := range workerEmptyFloors {
					if taskFloor.Floor == workerEmptyFloor.Floor && taskFloor.Floor == "2" {
						dispatchedFloors = append(dispatchedFloors, taskFloor)
					}
				}
			}

			// 判断是否在可允许的任务类型数量、物料类型数量范围内
			isCan := svc.isCanBeDoneForTaskTypeAndMaterialType(bountyTask, worker, dispatchedFloors, waitRollerList)
			if !isCan {
				continue
			}

			// 计算距离
			distance, err := svc.calAgvDistance(bountyTask, waitAgv.AgvID)
			if err != nil {
				log.Logger.Errorf("err: %v", err)
				continue
			}

			// buffer下ng料，从暂驻区A找
			if waitAgv.CurrentPosition == waitAgv.StayPointA {
				nearAgvList = append(nearAgvList, nearAgv{Agv: waitAgv, Distance: distance, DispatchedFloors: dispatchedFloors})
			} else {
				farAgvList = append(farAgvList, nearAgv{Agv: waitAgv, Distance: distance, DispatchedFloors: dispatchedFloors})
			}

			return nearAgvList, farAgvList, nil
		}
	}

	// 其他未知任务类型，返回错误
	return nil, nil, fmt.Errorf("mainTask.Type err: %v", bountyTask.TaskType)
}
