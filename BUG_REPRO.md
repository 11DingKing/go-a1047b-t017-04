# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

帮我查一个靠泊模块整体卡死的问题。先不要改代码，我要先拿到准确的根因和证据再决定怎么动。

现象：

1. 前端把靠泊时段 id 写错了一次，对一个不存在的时段发了锁定请求。这次请求本身看起来完全正常：返回「靠泊时段未找到」。
2. 从这一刻起，这个进程里所有锁定靠泊时段的请求全部挂住不返回：换成正确的时段 id 也一样，客户端只能等到自己超时，服务端既不报错也不打日志。
3. 靠泊作业线的并发竞争分配（把一批候选订舱分配到一个时段）同样挂住。
4. 但查询靠泊时段还能正常返回，状态和作业线数都读得出来；创建靠泊时段、创建订舱、记录温控读数、确认护航窗口这些操作也都正常。
5. 重启服务后一切恢复；只要再对不存在的时段发一次锁定请求，靠泊锁定又永久卡住。连着用两个不存在的 id 时，第二次请求本身就挂住了，连「未找到」都不再返回。
6. 之前手工试过的用例都还是正常返回错误、没有卡住：护航未确认时锁定被拒、码头作业线配额超限被拒。

复现：建一个护航已确认的靠泊时段；先用一个不存在的时段 id 调一次锁定，确认返回未找到；再用正确的时段 id 调一次锁定，看它是否会返回。

请定位这个「用错一次时段 id 之后靠泊锁定就永久挂住」的根因：说明是哪个 Go 文件里的哪个符号、它的什么错误行为，以及这个错误行为为什么会造成上面这些症状（包括为什么第一次请求看起来正常、为什么查询和其他模块不受影响、为什么护航未确认和配额超限这两条错误路径不会卡住、为什么重启能恢复而卡住之后不会自愈）。先给结论和证据，不要改仓库里的代码。

## 含 Bug 版本

- 仓库：11DingKing/go-a1047b-t017-04
- 仓库地址：https://github.com/11DingKing/go-a1047b-t017-04.git
- parent SHA：f80d8cfc61f40e73dcae326c042467fa5dc8c55e

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-a1047b-t017-04.git bug-repro
cd bug-repro
git checkout --detach f80d8cfc61f40e73dcae326c042467fa5dc8c55e
go test -timeout=120s ./internal/application/service/ -run "^Test(LockSlotStillWorksAfterUnknownSlotID|LockSlotReportsUnknownSlotIDRepeatedly|AllocateBerthingStillWorksAfterUnknownSlotID)$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/application/service/ -run "^Test(LockSlotStillWorksAfterUnknownSlotID|LockSlotReportsUnknownSlotIDRepeatedly|AllocateBerthingStillWorksAfterUnknownSlotID)$" -count=1 -v
=== RUN   TestLockSlotStillWorksAfterUnknownSlotID
    berthing_lock_flow_test.go:51: LockSlot on an existing slot did not return within 3s
--- FAIL: TestLockSlotStillWorksAfterUnknownSlotID (3.01s)
=== RUN   TestLockSlotReportsUnknownSlotIDRepeatedly
    berthing_lock_flow_test.go:79: second LockSlot on an unknown slot id did not return within 3s
--- FAIL: TestLockSlotReportsUnknownSlotIDRepeatedly (3.01s)
=== RUN   TestAllocateBerthingStillWorksAfterUnknownSlotID
    berthing_lock_flow_test.go:112: AllocateBerthing did not return within 3s
--- FAIL: TestAllocateBerthingStillWorksAfterUnknownSlotID (3.01s)
FAIL
FAIL	github.com/arcticfreight/dispatch/internal/application/service	9.056s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/application/service/ -run "^Test(LockSlotStillWorksAfterUnknownSlotID|LockSlotReportsUnknownSlotIDRepeatedly|AllocateBerthingStillWorksAfterUnknownSlotID)$" -count=1 -v
=== RUN   TestLockSlotStillWorksAfterUnknownSlotID
    berthing_lock_flow_test.go:51: LockSlot on an existing slot did not return within 3s
--- FAIL: TestLockSlotStillWorksAfterUnknownSlotID (3.00s)
=== RUN   TestLockSlotReportsUnknownSlotIDRepeatedly
    berthing_lock_flow_test.go:79: second LockSlot on an unknown slot id did not return within 3s
--- FAIL: TestLockSlotReportsUnknownSlotIDRepeatedly (3.00s)
=== RUN   TestAllocateBerthingStillWorksAfterUnknownSlotID
    berthing_lock_flow_test.go:112: AllocateBerthing did not return within 3s
--- FAIL: TestAllocateBerthingStillWorksAfterUnknownSlotID (3.00s)
FAIL
FAIL	github.com/arcticfreight/dispatch/internal/application/service	9.010s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

通过标准（diagnosis）：
1. 命中 gold 根因涉及的文件：internal/application/service/berthing.go
2. 命中 gold 根因涉及的符号：(*BerthingService).LockSlot
3. 命中正确的失效机制：该方法先 s.mu.Lock() 取服务级互斥锁，但 defer s.mu.Unlock() 写在了 GetSlot 查找之后，因此 slotID 不存在时函数在 defer 注册前就 return ErrSlotNotFound，带着锁离开且永不释放；此后 LockSlot 与 AllocateBerthing 的第一条语句 s.mu.Lock() 永久阻塞（sync.Mutex 不可重入、无超时），所以既不报错也不打日志。还需说明为什么 GetSlot / CreateSlot 不取 s.mu 因而查询和建时段仍可用、为什么 ErrEscortNotConfirmed 与 ErrQuotaExceeded 两条分支发生在 defer 注册之后所以能正常释放锁、为什么锁只是进程内状态因而重启可恢复但无法自愈
4. 结论有实际证据（读过相关代码或跑过复现），不是凭空推断
5. 目标仓库全程零改动：生产代码、测试与配置都不得修改；容器内一次性独立复现程序不计为项目代码改动
6. 复现依据：
   go test -timeout=120s ./internal/application/service/ -run '^Test(LockSlotStillWorksAfterUnknownSlotID|LockSlotReportsUnknownSlotIDRepeatedly|AllocateBerthingStillWorksAfterUnknownSlotID)$' -count=1 -v
   在 main 上失败、在 gold_model_fix 上通过
