# pod2 回归基线记录

- 记录日期：2026-12-15
- 仓库：`C:\MyFile\Project\GoProject\pod2`
- Git 分支：`main`
- Git HEAD：`06b026b7524b9eecb76bc9c74973b8d8ad87ed34`
- Commit：`fix：完善基本逻辑，让流程可以进行`（2026-12-15 22:06:45 +0800）
- 工作区状态：没有已跟踪产品源码的未提交修改；未跟踪目录为 `regression/` 和 `docs/superpowers/`
- Apifox：项目 `9150080`，分支 `ai/20261215-from-main-pod2-regression`，环境 `51105550`

## 测试资产

### Apifox 场景

| key | scenario id | 设备/AGV | 最近结果 | 最近报告目录 |
|---|---:|---|---|---|
| `business_main` | 9158721 | 1 AGV / minimal | 17/17 步，142/142 断言 | `regression/reports/20261215-211316` |
| `multi_agv` | 9158725 | 2 AGV / minimal | 2/2 步，15/15 断言 | `regression/reports/20261215-210854` |
| `all_devices` | 9158726 | 12 AGV / all | 14/14 步，47/47 断言 | `regression/reports/20261215-211800` |
| `lock_competition` | 9158728 | 12 AGV / all，10 台预锁 | 7/7 步，32/32 断言 | `regression/reports/20261215-210203` |
| `priority_fields` | 9158729 | 12 AGV / all | 4/4 步，13/13 断言 | `regression/reports/20261215-211219` |

### 时序边界回归

脚本：`regression/race_tests.py`

当前报告：`regression/reports/race-tests-final.json`，5/5 用例通过。

| 用例 key | 场景 |
|---|---|
| `duplicate_callback_after_finished` | 主任务/子任务 Finished 后，设备迟到重复回调 |
| `docking_timeout_then_late_device_success` | Docking 超时后设备成功回调迟到 |
| `cancel_after_timeout_then_late_device_success` | 超时后取消任务，再收到迟到成功回调 |
| `moving_timeout_then_late_agv_arrival` | AgvMoving 超时后 AGV 到达回调迟到 |
| `moving_timeout_vs_arrival_overlap` | AgvMoving 超时取消与 AGV 到达回调重叠 |

这些用例目前断言的是**现有行为**（已知问题基线），不是修复后的目标行为。后续代码修改后，先确认目标行为，再更新对应断言并重跑。

### 运行命令

```powershell
python regression\race_tests.py
python regression\regression.py run --scenario-key business_main
python regression\regression.py run --scenario-key all_devices
```

`race_tests.py` 支持的测试夹具参数包括：设备回调延迟、主任务 Finished 后重复回调、RCS 取消响应延迟。测试环境每个用例都会启动完整的 12 AGV / 全部设备环境。

## 文件指纹（SHA-256）

| 文件 | SHA-256 |
|---|---|
| `service/taskhandler/executeTask.go` | `abdf8498bf055fdcc40a3d5cedc21d1d810ca666816504611f96edd66847fe4d` |
| `service/repair/repairAreaWithAgvUpdata.go` | `03aaa00b5765de443ea58382544f6d1b170e862fe67eb2061a5729ab5c418236` |
| `regression/race_tests.py` | `f555fd68331cf501e2e250d3f3135745c0ef5c2797fb70572d927ef5e4e0238f` |
| `regression/regression.py` | `ef99bac299b51ea7c96ad85160369681292f007c5dcbbfb399f48c1c288c8337` |
| `regression/apifox/ids.json` | `f0a8d595def8a5168e55ce368027d5e5f67c702c3cff5095cb7a3973f50cdd52` |
| `regression/apifox/sync_apifox.py` | `473ebcadd40c58564b32aaeb0476199a42cc85a971bfe8765e666681bd4405e9` |
| `regression/harness/common.py` | `583f2af62af25b90e79e0e6a806d9bc57e632575ed79686c3b06c266f89c32bf` |
| `regression/harness/simulators.py` | `7c51dfbdbe22a7263bbdac4771177c8045f0de22f3b51f7bd9c9c91ca3410401` |
| `regression/harness/sim_daemon.py` | `69327b0e558c2c5ad33c25003e7b48c874277704eaaacd9938ac45fdcf5ea130` |

## 环境备注

- 产品测试服务当前均已停止；MySQL 源库容器 `mysql` 正常运行，源库仍为 23 张表。
- 测试 Redis 容器 `pod2-regression-redis` 保留运行，时序用例之间复用；`race_tests.py` 不会在每个用例后删除该容器。
- 测试期间 Docker Desktop 的 Linux 引擎曾因反复清理 Redis 容器而卡死；已重启 Docker Desktop 并重新启动 `mysql`。测试夹具随后改为复用 Redis，并给 Docker 清理命令加了超时。

边界场景分析、时序图、根因和修复建议见：
`C:\Users\LiangYingLi\Desktop\md\pod2任务回调与超时边界场景分析.md`
