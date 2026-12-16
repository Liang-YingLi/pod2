# 主任务与子任务状态机设计

日期：2026-12-15
状态：待评审

## 1. 意图

现在主任务 `MainTask` 和三类子任务 `AgvTask`、`RollerTask`、`TcsTask` 的状态由二十多个文件、一百多处代码直接赋值并写库。状态的合法流转、当前状态检查和副作用混在定时轮询、RCS/设备回调、人工恢复和前端重置里；并发入口之间已有不少互相判断对方状态的补丁。

这次要把“有哪些状态、从哪个状态能因为什么事件转到哪个状态、转移时哪些本地数据必须一起变”集中管理起来，同时保留现有的触发入口和外部协议。目标是让状态不再被随意覆盖，后续加状态时只改一处并有自动检查兜底，而不是把整个任务调度重写成事件引擎。

## 2. 目标与非目标

### 目标

- 四类任务的状态定义、合法转移、守卫条件集中到一处。
- 状态的唯一写入口是状态机；业务代码不能再直接改这四个状态字段。
- 同一次业务操作涉及的多个任务状态和本地关联字段原子更新，并发时只有一个入口能成功。
- 状态值、数据库表结构、HTTP 接口和前端展示保持不变。
- 后续新增状态或绕过状态机的改动会被测试/CI 拦下。
- 保留现有触发方式：定时轮询、RCS 回调、设备回调、人工操作各自还在原处，但只负责发出事件。

### 非目标

- 不做事件队列、独立调度引擎或统一事件总线（方案 C）。
- 不改外部设备协议状态，例如 `TcsTask.TaskStatus` 中设备上报的 `"1"`、`"7"`、`"-1"`。
- 不改每层完成进度 `FinishFloors`、`TaskCancelStatus`、Worker/Port/AGV 锁和启用状态、`AgvIdleScheduleTask`。
- 不新增自动重试、补偿任务或状态历史表；外部调用失败后的重试仍由现有轮询负责。
- 不引入第三方状态机库。

### 反目标

- 守卫里做 HTTP/RCS 调用或修改状态。
- 在一个数据库事务里调用外部设备。
- 保留“任何函数拿到整行模型就能顺手改状态再写回”的 DAO 用法。

## 3. 方案选择

考虑过三种做法：

- A：只加校验层，业务代码自己写库。改动小，但仍能绕过，也解决不了并发覆盖。
- B：状态机作为唯一写入口，转移规则带守卫和本地动作；触发入口保留。**选这个。**
- C：状态机加事件调度引擎，接管触发时机、超时、重试和顺序。对当前项目改动和运行风险都过大。

B 的边界要明确：状态机只管状态和必须与状态一起提交的本地数据；**RCS/TCS/Roller 的外部调用、Redis 操作、报警发送仍留在触发入口**，因为这些操作无法进入数据库事务，失败语义也和状态写入不同。外部调用成功后再发出事件，和在现有代码里“先发指令，成功才改状态”的顺序一致；现有代码里状态先变、再做外部调用的地方也保持原顺序。

触发入口分散本身保留。要消灭的是“触发点顺便直接改状态”，不是把回调都塞进一个地方。

本次不改变现有业务规则和状态落库结果：状态机只把现有写入集中并加并发保护，判断条件按现有代码明确写出的来，不为了整理而收紧、修复或删除任何现有分支。现有代码中明确发生的覆盖（例如取消流程会把已完成的子任务写成 Failed）也原样保留；只有纯粹由并发时序造成的状态互相覆盖，才由状态机的条件更新决定谁生效。

## 4. 管理范围

只管理这四个生命周期状态字段：

| 实体 | 字段 | 初始状态 |
|---|---|---|
| 主任务 | `MainTask.Status` | `Raw` |
| AGV 子任务 | `AgvTask.TaskStatus` | `AgvMoving` |
| Roller 子任务 | `RollerTask.RollerTaskStatus` | `Ready` |
| TCS（Buffer/Lifter）子任务 | `TcsTask.PortTaskStatus` | `Ready` |

主任务合法状态（沿用库里的字符串值）：

`Raw`、`Dispatched`、`AgvMoving`、`AgvArrived`、`Docking`、`DockingCompleted`、`AgvContinue`、`AgvMovingToRepair`、`AgvArrivedInRepair`、`DockingTimeOut`、`RCSCancel`、`frontCancel`、`11`（子任务创建失败）、`20`（需求取消）、`21`（需求改变且无可用层）、`22`（lifter 双层中断文案值）、`23`（到达但设备离线）、`Finished`、`Failed`。

其中 `Finished`、`Failed` 是正常流程的终态，但按现状仍允许前端重置（前端重置只排除 `Docking`）。`frontCancel` 是“前端取消处理中”的中间态：正常流转不接受，只允许前端重置再次进入和取消完成事件转到 `Failed`。`11` 只在子任务创建失败流程里瞬时写入后转入 `Failed`，要原样保留这个写入顺序。

AGV 子任务状态：`AgvMoving`、`AgvArrived`、`AgvContinue`、`AgvMovingToRepair`、`AgvArrivedInRepair`、`Finished`、`Failed`。现有代码还判断历史值 `DockingCompleted` 和空字符串（`SyncAgvTaskStatus` 会写空字符串，但这个函数从未被调用）；这两个值保留识别，用于兼容存量数据和现有判断分支。

Roller/TCS 子任务状态：`Ready`、`Docking`、`DockingCompleted`、`Finished`、`Failed`。

数据关系按现有代码实际使用方式定为不变量：一个主任务最多对应一条 AGV 子任务、一条 Roller 子任务、一条 TCS 子任务。现有代码的子任务 ID 是复用的：主任务保存了 `RollerTaskFrom`、`TcsTaskFrom`、`RcsUUID`，外部任务取消后重新生成仍使用同一个 ID，取消只改子任务状态、不删行，`regenMidwareTask` 也按 `main_task_id` 更新已有子任务行。因此迁移时保留这个 ID 生命周期：每个主任务每类子任务只有首次创建时插入一行，之后的重试、取消、重新生成都只推进这一行的状态和字段，不新建子任务行。状态机操作按 `main_task_id` 取这一行；查出 0 条或多条时记错误并放弃本次流转，不猜测、不批量更新。首版不加数据库唯一索引或表结构变更，靠“首次创建只走一个事务入口 + 上线前查重”保证；如果上线前查出历史重复/孤儿记录，先人工处理或一次性脚本收敛。

所有现有状态值都保留，不移除、不合并、不改字符串。`SyncAgvTaskStatus` 从未被调用，迁移时可以删除这个死代码，但保留空状态值在存量数据里的识别。上线前只需只读确认活动任务里是否存在同主任务多条子任务或孤儿记录（见上一段）；旧状态值不再作为发布前置清理项。

## 5. 状态机的形状

### 5.1 核心概念

- **状态**：四类实体各自的合法值，集中定义，数据库存的还是原来的字符串。
- **事件**：某件事已经发生，例如“AGV 到料口了”“设备上报完成”“检测到 RCS 取消了任务”。事件只表达已发生的事实，不携带“该转成什么”的任意指定。
- **转移**：`From + Event -> To`，同一个状态和事件只允许一条转移。
- **守卫**：转移前必须成立的业务条件，只读当前事务内的数据，不做外部调用、不写库。
- **本地动作**：必须在同一个数据库事务里完成的配套修改，例如一起改子任务状态、写 `ArrivalTime`/`DockingStart`、解锁 Port/AGV、更新维修区计数、写 `CancelReason`。
- **操作**：对调用方暴露的命名函数，表示一个完整业务动作，内部在一个事务里执行一个或多个实体的转移。例如“AGV 到料口”同时推进 AGV 子任务和主任务，“任务继续”同时推进主任务、AGV、Roller、TCS 并解锁 Port。一个操作要么全部生效，要么全部不生效。
- **触发入口**：现有回调、轮询和人工接口。触发入口负责外部调用和前置检查，然后把事件交给操作。

创建任务记录也走状态机包：四个任务表的插入只能经过状态机包提供的创建函数/操作，初始状态只能在状态机包内设置。主任务创建时用 `Raw`；三类子任务在外部任务生成成功后，由“创建子任务并推进主任务”这一个事务操作同时插入子任务记录并把主任务从 `Dispatched` 推到 `AgvMoving`。这样主任务流转失败或冲突时不会留下孤儿子任务记录。创建不是“从旧状态转到新状态”，因此不写成转移，但同样不能绕过状态机包。

状态机包还负责它所在转移里写到的字段（如任务 ID、时间、取消原因、解锁范围）；这些字段的业务修改只能通过具体字段更新方法或状态机操作完成，禁止触发入口拿着旧快照整行保存，避免把状态机刚写入的字段覆盖回去。

### 5.2 入口怎么用

触发入口不再加载模型改 `Status` 再调 DAO。正常流程变成：

1. 按当前状态查出候选任务（读查询可以继续用）。
2. 做外部前置动作或外部调用；失败就按现有逻辑返回/跳过，状态不动。
3. 调用状态机操作，参数是任务 ID 和业务数据。
4. 操作内部在一个事务中重新读取任务、按固定顺序锁行、检查守卫、用带旧状态条件的更新落库、执行本地动作并提交。
5. 提交成功后才继续做原先在状态修改之后的外部动作（如通知 RCS 继续、发送报警）。

如果任务已被别的入口推进（更新行数为 0）或当前状态不接受这个事件，返回“未生效/冲突”，记日志，不重试、不覆盖；轮询下一轮自然再看。外部回调和人工接口仍返回原来的 HTTP 成功响应，避免设备侧重复回调。

### 5.3 主任务转移表

以下事件名是设计用名，代码里用统一前缀的常量。守卫和本地动作里“沿用现有逻辑”的部分都来自对应代码路径，迁移时逐条搬过来，行为不放大。

| 当前状态 | 事件 | 新状态 | 守卫 / 同事务本地动作 |
|---|---|---|---|
| Raw | `EvDispatch` | Dispatched | 守卫：Worker/AGV 匹配有效。动作：写 AgvID、RollerID、PortFloor、ExecuteFloors、BountyCount；Worker 置 Working、AGV 上锁 |
| Raw | `EvDispatchTimeout` | Failed | 守卫：创建超时。动作：写取消原因 |
| Raw | `EvFrontEndCancel` | frontCancel | 见 5.3.1 |
| Dispatched | `EvDispatchRollback` | Raw | 分配失败回滚；释放 Worker/AGV 锁 |
| Dispatched | `EvDispatchTimeout` | Failed | 守卫：创建超时；子任务取消状态由动作收口 |
| Dispatched | `EvSubtasksGenerated` | AgvMoving | 前提（触发方保证）：三类子任务生成成功。动作：写 AgvTaskID、RollerTaskID、TcsTaskID、RcsStartTime；同一事务插入三条子任务记录（初始状态） |
| Dispatched | `EvSubtaskCreateFailed` | `11` | 守卫：重发次数耗尽。触发方先完成外部取消；动作：子任务置 Failed、写取消原因、解锁 |
| `11` | `EvSubtaskCreateFailedResolved` | Failed | 保留现有“先写 11、马上写 Failed”的两步顺序；动作：写取消原因 |
| Dispatched | `EvFrontEndCancel` | frontCancel | 见 5.3.1 |
| AgvMoving | `EvAgvArrived` | AgvArrived | 与 AGV 子任务同一事务推进；动作：写 AGV 当前位置 |
| AgvMoving | `EvAgvMovingTimeout` | Failed | 守卫：`RcsStartTime` 超时。触发方先完成 RCS/子任务取消和报警；动作：子任务置 Failed，按现状只解锁 Port |
| AgvMoving | `EvRcsTaskCancelled` | RCSCancel | 检测到 RCS 侧已取消 |
| AgvMoving | `EvFrontEndCancel` | frontCancel | 见 5.3.1 |
| AgvArrived | `EvDockingStarted` | Docking | 守卫：TCS、Roller 子任务都已是 Docking。动作：写 DockingStart |
| AgvArrived | `EvDeviceOffline` | `23` | 到达后发现设备离线 |
| AgvArrived | `EvDemandMismatch` | `21` | 到达后发现料口需求改变且无匹配层 |
| AgvArrived | `EvSubtaskCreateFailed` | `11` | 守卫：重发次数耗尽；动作同 Dispatched 的同类事件 |
| AgvArrived | `EvDockingTimeout` | DockingTimeOut | 守卫：从 AGV 到达起超时。触发方先发报警 |
| AgvArrived | `EvRcsTaskCancelled` | RCSCancel | |
| AgvArrived | `EvFrontEndCancel` | frontCancel | 见 5.3.1 |
| Docking | `EvDockingCompleted` | DockingCompleted | 守卫：TCS、Roller 子任务都已是 DockingCompleted |
| Docking | `EvLifterAbortFinished` | Finished | 守卫：lifter 双层中断条件（`TaskCancelStatus==2`、Caller 为 Lifter、已完成一层、lifter 任务已清空，沿用现有检查）。触发方先做外部取消；动作：子任务置 Finished、写中断原因、解锁 |
| Docking | `EvDockingTimeout` | DockingTimeOut | 守卫：到达超时；触发方先发报警 |
| Docking | `EvRcsTaskCancelled` | RCSCancel | |
| DockingCompleted | `EvContinue` | AgvContinue | 守卫：任务类型不是 DownNg。动作：AGV 子任务置 AgvContinue；Roller/TCS 置 Finished；解锁 Port |
| DockingCompleted | `EvMoveToRepair` | AgvMovingToRepair | 守卫：任务类型是 DownNg。动作：AGV 子任务置 AgvMovingToRepair；Roller/TCS 置 Finished；解锁 Port |
| DockingCompleted | `EvRcsTaskCancelled` | RCSCancel | |
| DockingCompleted | `EvFrontEndCancel` | frontCancel | 见 5.3.1 |
| AgvContinue | `EvContinueCompleted` | Finished | 与 AGV 子任务同一事务完成；动作：非 DownNg 解锁 Port、解锁 AGV |
| AgvContinue | `EvRcsTaskCancelled` | RCSCancel | |
| AgvContinue | `EvFrontEndCancel` | frontCancel | 见 5.3.1 |
| AgvMovingToRepair | `EvArrivedInRepair` | AgvArrivedInRepair | 与 AGV 子任务同一事务；动作：写 AGV 当前位置 |
| AgvMovingToRepair | `EvRcsTaskCancelled` | RCSCancel | |
| AgvMovingToRepair | `EvFrontEndCancel` | frontCancel | 见 5.3.1 |
| AgvArrivedInRepair | `EvLeaveRepair` | AgvContinue | 与 AGV 子任务同一事务；提交后由触发方通知 RCS 继续 |
| AgvArrivedInRepair | `EvRcsTaskCancelled` | RCSCancel | |
| AgvArrivedInRepair | `EvFrontEndCancel` | frontCancel | 见 5.3.1 |
| `20` | `EvAbnormalCleanup` | Failed | 现有异常列表就包含 20，原样保留 |
| `21`、`23` | `EvAbnormalCleanup` | Failed | 触发方先取消子任务；动作：子任务置 Failed、解锁 AGV/Port、写取消原因 |
| RCSCancel | `EvRcsCancelResolvedFailed` | Failed | 触发方按现有分支完成外部取消和设备状态判断；动作：对应子任务置 Failed、按现有分支解锁 |
| RCSCancel | `EvRcsCancelRaceFinished` | Finished | 守卫：AGV 子任务已处于 AgvContinue（现有并发补偿分支）；动作：按现有分支完成 AGV 子任务、解锁 |
| DockingTimeOut | `EvManualRecover` | Failed | 守卫：人工恢复条件满足（现有检查）。触发方先完成 RCS 取消；动作：子任务置 Failed、解锁、写恢复原因 |
| DockingTimeOut | `EvFrontEndCancel` | frontCancel | 见 5.3.1 |
| frontCancel | `EvCancelCompleted` | Failed | 外部取消已尝试、子任务状态已收口；动作：写取消原因 |

`EvFrontEndCancel` 按现状保留：除 `Docking` 外，任意状态（包括 `Finished`、`Failed`、正在取消中的 `RCSCancel`/`frontCancel`/`21`/`23`，以及 `11`/`20`/`22`/`DockingTimeOut`）都可以进入或保持 `frontCancel`，然后走 `EvCancelCompleted` 到 `Failed`。这是唯一的终态例外。

`EvRcsTaskCancelled` 按现状保留：从除 `Failed`、`Finished`、`RCSCancel`、`frontCancel` 以外的任意状态进入 `RCSCancel`（对应现有 `GetDoingMainTask`），包括 `DockingTimeOut`、维修区状态、`11`/`20`/`21`/`22`/`23`。虽然 `DockingTimeOut` 的注释写着只能人工处理，但现有 `RcsCancel` 确实能改到它，本次不收紧。

保留现有超时并发补偿分支：`AutoTaskCancel` 把 `AgvArrived`/`Docking` 超时的任务写成 `DockingTimeOut` 后，若此时 AGV 子任务已经是 `DockingCompleted`/`AgvContinue`/`Finished`，接着改写成 `Finished`。迁移后用两条转移表达：

| 当前状态 | 事件 | 新状态 | 说明 |
|---|---|---|---|
| DockingTimeOut | `EvDockingTimeoutRaceFinished` | Finished | 守卫：AGV 子任务状态为 `DockingCompleted`、`AgvContinue` 或 `Finished`；动作按现状解锁 AGV、不改 Port |

`20`（需求取消）按现有异常列表走 `EvAbnormalCleanup` 到 `Failed`；`22`（lifter 中断文案值）和 `11` 没有现有的自动清理分支，不额外增加，只保留现有可触及的流转：RCS 取消、前端重置。

子任务被取消/结束的流转按现状没有严格检查当前状态：例如 `CancelSubtasks` 对除 `Failed` 外的 TCS/Roller/AGV 子任务都会写 `Failed`，`LifterTaskAbort` 会直接写 `Finished`。这些明确存在的覆盖原样保留，不按“终态不可变”收紧。

#### 5.3.1 前端重置的边界

前端重置保持现状：

- 守卫与现有一致：只有 `Docking` 不允许重置，其余状态全部允许（终态、正在取消中、`11`/`20`/`22`、`DockingTimeOut` 都可以）。
- 先写 `frontCancel`，调用 `CancelSubtasks`；即使外部取消失败也记日志并继续；然后按 AGV 号把该 AGV 名下所有非 `Failed`/非 `Finished` 的 AGV 子任务写成 `Failed`；最后主任务写 `Failed`。这一范围和顺序原样保留，不改成只处理主任务自己的子任务。
- 进程如果在前端重置中途退出，留下的 `frontCancel` 按现状没有自动清理分支，本次不新增。不引入新的自动取消/兜底轮询。

### 5.4 AGV 子任务转移表

| 当前状态 | 事件 | 新状态 | 说明 |
|---|---|---|---|
| AgvMoving | `EvArrivedAtPort` | AgvArrived | 与主任务同一操作；写 ArrivalTime |
| AgvArrived | `EvContinue` | AgvContinue | 主任务正常继续时与主任务同一事务 |
| AgvArrived | `EvMoveToRepair` | AgvMovingToRepair | 主任务为 DownNg 时与主任务同一事务 |
| AgvMovingToRepair | `EvArrivedInRepair` | AgvArrivedInRepair | 与主任务同一操作 |
| AgvArrivedInRepair | `EvLeaveRepair` | AgvContinue | 与主任务同一操作；外部 RCS 继续在提交后 |
| AgvContinue | `EvContinueCompleted` | Finished | 与主任务同一操作 |
| 任意状态（`Failed` 除外） | `EvCancelled` | Failed | 取消流程按现状只排除 `Failed`，所以已 `Finished` 的子任务也会被写成 `Failed`，原样保留 |
| 任意状态（已是 `Finished` 时无操作） | `EvAbortedFinished` | Finished | lifter 双层中断等按现状直接写 `Finished`，不检查原状态 |

### 5.5 Roller / TCS 子任务转移表

两个实体共用同样的状态和转移规则。

| 当前状态 | 事件 | 新状态 | 说明 |
|---|---|---|---|
| Ready | `EvDockingStarted` | Docking | 外部对接指令发送成功后触发；重复发送时保持 Docking 不来回覆盖 |
| Ready、Docking（及已是 DockingCompleted） | `EvAllFloorsFinished` | DockingCompleted | 守卫：`FinishFloors` 全部为完成；只接受尚未取消/失败的子任务，迟到的设备回调不把 Failed/Finished 拉回来 |
| 任意状态（已是 Finished 时无操作） | `EvContinueCompleted` | Finished | 主任务继续时按现状直接写 `Finished`，不检查原状态 |
| 任意状态（`Failed` 除外） | `EvCancelled` | Failed | 取消流程按现状只排除 `Failed`，所以已 `Finished` 的子任务也会被写成 `Failed`，原样保留 |
| 任意状态（已是 `Finished` 时无操作） | `EvAbortedFinished` | Finished | lifter 双层中断等按现状直接写 `Finished`，不检查原状态 |

设备回调里的 `FinishFloors` 更新、`TcsTask.TaskStatus` 设备原始状态更新，不属于状态机，继续按现有逻辑做。

### 5.6 触发入口和对应操作

迁移范围就是当前所有写状态的位置，入口和外部调用顺序保持不变：

| 现有入口 | 迁移后的职责 |
|---|---|
| `sharebountypool` 分配 Worker/失败回滚 | 调分配/回滚操作；Redis 操作留在原处 |
| `CheckAndGenMidWareTask` | 外部生成三类子任务；成功后由 `EvSubtasksGenerated` 操作在同一事务里插入子任务记录并推进主任务；失败计数留在原处，耗尽时先外部取消，再按现状依次写 `11` 和 `Failed`（两步都走状态机） |
| `SendDockingTaskAction` | 离线/需求变化检查后发事件；发 TCS/Roller 对接指令成功后分别推进子任务 Ready->Docking，两边都成功且主任务仍为 AgvArrived 时推进主任务 |
| `CheckDockingStatus` | 两边子任务都 DockingCompleted 后推进主任务；lifter 二层再次发对接指令和 FinishFloors 修改保持原样 |
| `SendTaskContinue` | 调“任务继续/去维修区”操作（主任务 + AGV + Roller/TCS + Port 解锁一个事务），提交后调 RCS 继续 |
| `agvCallBack` | AGV 到料口、继续完成、到维修区各调对应联合操作 |
| `deviceTaskCallback` | 更新 FinishFloors/设备原始状态；全部层完成时推进子任务 |
| `leaveRepairArea` | 调“离开维修区”操作，提交后调 RCS 继续 |
| `RcsCancel` | 检测到 RCS 状态 `5` 后调 `EvRcsTaskCancelled` |
| `AutoTaskCancel` | 守卫判断、外部取消/报警后，分别调超时、异常清理、RCSCancel 解决等操作；保留现有超时并发补偿（`DockingTimeOut -> Finished`）分支；`frontCancel` 保持现状不新增处理 |
| `LifterTaskAbort` | 外部取消成功后调 lifter 中断操作 |
| `TaskRecover` | 人工恢复检查和外部取消成功后调 `EvManualRecover` |
| `ResetMainTask` | 除 Docking 外任意状态先 `EvFrontEndCancel`，外部取消子任务（失败也继续），按 AGV 号扫描非 Failed/Finished 的 AGV 子任务置 Failed，再 `EvCancelCompleted`；延迟解锁保留 |
| `CancelSubtasks` | 改为“外部取消 + 子任务状态机收口”的组合函数，不再直接赋值 |

主任务创建（`GenMainTask` 的 CreateLoad/CreateUnload）改为调用状态机包的主任务创建函数，初始状态 `Raw`，不在业务代码里给状态字段赋值。

`SyncAgvTaskStatus` 从未被调用，可以删除这个死代码，但 `AgvTask` 为 `DockingCompleted` 的现有判断（例如超时并发补偿分支）保留。

## 6. 一致性、事务与失败处理

### 6.1 唯一写入口

- 状态值只在转移表中定义一次；状态常量和“活跃/终态状态集合”放在一个低层状态定义包里，DAO 和服务都从这里引用，不再各写一份查询列表。
- 四个任务 DAO 新增带旧状态条件的更新方法（例如 `UPDATE ... SET status=? ... WHERE main_task_id=? AND status=?`），状态字段只能通过这些方法改。
- 四张任务表的插入只能走状态机包的创建函数/操作；业务代码不能直接 `Create` 带初始状态的任务行。
- 删除四张任务表的整行保存式更新方法（`UpdateMainTaskTODB`、`UpdateAgvTaskTODB`、`UpdateRollerTaskTODB`、`UpdateTcsTaskTODB` 按传入结构体更新所有非零字段的用法）。改为按明确列更新的方法，例如只改 `floors`、`execute_floors`、`repeat_count`、`finish_floors`、`roller_task_from`、`tcs_task_from`、`rcs_uuid`；涉及状态的更新一律走状态机操作。这样即使触发方持有的是外部调用前读出的旧快照，也不会把状态机刚写的字段覆盖回去。
- 原 `UpdateMainTaskStatus`、`UpdateDockingStart` 等带状态写入的方法删除或改为只改非状态字段。
- 原来 `global` 里的任务状态常量和两个状态列表迁移后删除，避免同名两套值。

### 6.2 事务边界

- 一个操作对应一个数据库事务。事务里按固定顺序锁定本次涉及的任务行（主任务、AGV、Roller、TCS，再到 Port/AGV/Worker 等关联行），重新读取当前值，检查守卫，执行各状态的条件更新和本地动作，提交。
- 任何一步条件更新影响行数为 0，整个操作回滚并返回冲突，不做部分修改。
- 外部 HTTP/RCS/TCS/Roller 调用、Redis 操作、报警发送都不在事务里。外部调用和状态写入之间的窗口与今天一样存在，因此外部指令仍可能重复发送；现有轮询重发机制保留。本次只保证数据库状态不并发覆盖、不出现主任务和子任务各改一半。
- 守卫只读数据库。触发入口里依赖设备在线状态、设备任务编号是否清空、超时配置等判断仍留在原处，作为是否发出事件的前置条件。
- 本地动作失败即回滚；操作返回错误，由原触发方记日志并在下一轮重试。

### 6.3 返回值和日志

操作返回三类结果：已生效、当前状态不接受/守卫不成立（忽略）、并发冲突。忽略和冲突都不修改状态，写结构化日志：任务类型、任务 ID、事件、当前状态、目标状态、冲突原因。成功转移也记一条日志，便于现场排查卡单。不新增状态历史表。

## 7. 如何防止以后被绕过

只写文档和口头约定不够，按下面三层落实：

1. **结构上**：业务代码拿到的 DAO 没有“连状态一起更新”的通用方法；触发点只能调状态机操作。新增状态必须加到状态定义和转移表。
2. **自动检查上**：作为 `go test ./...` 的一部分增加两类测试。
   - 转移表完整性：每个已定义状态都有归属，每条转移的起止状态合法，`(当前状态, 事件)` 不重复；除明确列出的覆盖事件（前端重置、取消/中断覆盖、现有超时补偿）外，终态没有出边；未定义状态/事件拒绝。现有 `11`/`20`/`22` 和历史 AGV 状态也必须在表中有明确归属。
   - 架构测试：用 AST/类型信息扫描全仓，禁止在状态机包外给四个任务状态字段赋值或给四个任务表插入带初始状态的行；禁止任务 DAO 中除条件更新方法外出现状态列写入，禁止业务代码整行保存这四张任务表；检查 `global` 里不再残留第二套任务状态常量。测试失败即 CI 失败。
3. **数据库侧（后续可选）**：可以再给状态列加 `CHECK` 约束限制取值范围，但它不校验流转且当前项目用 AutoMigrate 管理表，首版不为它增加迁移风险。CI 检查已经能拦住误用。

这些检查保证“不小心绕过很难、会被拦下”；故意用原始 SQL 绕过仍然无法从代码层面绝对禁止，必须靠评审和代码主管规范，这一点不夸大。

## 8. 与现状保持一致的部分和仅有的变化

以下现状全部原样保留：

- 所有状态字符串（包括 `11`/`20`/`22` 和历史 AGV `DockingCompleted`/空值）、数据库表结构、HTTP 接口、前端展示。
- 前端重置的触发范围、处理顺序、按 AGV 号扫描子任务、失败也继续收口、无进程中断兜底。
- `AutoTaskCancel` 的超时并发补偿分支（`DockingTimeOut -> Finished`）、异常状态列表、RCS 取消可覆盖的状态范围、取消/中断对子任务终态的覆盖行为。
- 各触发入口的外部调用顺序和条件判断。原有 `11` 的两步写入顺序、`frontCancel` 两步写入顺序也保留。

仅有的变化来自状态机本身的目标：

- 重复/过期事件不再直接覆盖状态；并发写入时用旧状态条件决定谁生效，输的一方记日志不覆盖。
- 同一业务操作内的主任务、子任务和本地锁更新在同一个事务里提交；子任务记录与主任务推进同时创建，不再出现改一半或孤儿记录。失败或并发情况下这些修复行为与现状不同。
- 状态写入必须经过状态机，不能再用整行保存或直接赋值。

## 9. 迁移与验收

实现可以按“状态定义和转移表 -> 一个实体 -> 其余入口”推进，但因为不同入口共享任务，**必须全部迁移完并启用强制检查后再一起发布**，不能只发布一部分入口让剩下入口继续直接写状态。

上线前检查：

- 活动任务里没有同一主任务对应多条同类型子任务，也没有找不到主任务的孤儿子任务；如有先收敛。
- 所有写这四个状态字段的位置都已替换或删除；架构测试通过。
- 原有主流程逐一验证：正常上料/下料、Buffer NG、AGV 到料口/维修区、对接/继续、超时取消、RCS 取消、lifter 双层中断、设备离线/需求变化、人工恢复、前端重置。
- 现有容易被“顺手修正”的特殊行为也要有验证用例：前端重置终态/取消中任务、重置按 AGV 号改子任务、超时并发补偿、RCS 取消覆盖 `DockingTimeOut`、取消把已 `Finished` 子任务改 `Failed`、`11` 的两步写入。
- 重复事件和并发事件只产出一条合法流转；数据库状态与子任务状态一致。

无数据库结构变更、无状态值变更，存量数据不需要按状态值清洗；回滚只需回退代码版本。状态机上线后产生的状态都是现有值，回退版本能继续识别。

## 10. 留给实现者的自由度

- 包的具体目录名、文件名、操作函数命名（建议独立一个状态机包，内部按实体分文件）。
- 事务内锁定和条件更新的具体 SQL/ORM 写法、锁顺序的细节（保证固定顺序即可）。
- 状态值类型用自定义字符串类型还是字符串常量、测试用 AST 还是类型分析实现，只要满足第 7 节。
- 日志格式和测试用数据库方式（单元测试不依赖真实 MySQL；需要数据库的验证可标记为本地/集成测试）。

不重新讨论的决定：选 B 不做事件引擎；状态值和表结构不变；外部调用留在触发入口；状态和转移关联字段只能经状态机/明确列更新写入；任务行创建也只能走状态机包；同一主任务每类子任务只有一条；用测试和结构约束防止绕过。
