# BENZHI_README

## 项目说明

- 项目：11DingKing/go-a1047b-t017-04
- 项目用途：旺季北极航线订舱与温敏货物在途保障后端服务。面向承运人货运调度团队，围绕 订舱单、温控货柜批次、目的港靠泊计划 三类核心实体，为货运调度主管、 冷危货物操作员、舱位规划员提供协同作业能力。
- Go 工具链：`golang:1.26`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-74-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-74-arm64 linux/arm64
docker run -it benzhi-task-74-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-74-arm64:latest
```

## 题目验证命令

1. 预期退出码 1：`go test -timeout=120s ./internal/application/service/ -run "^Test(LockSlotStillWorksAfterUnknownSlotID|LockSlotReportsUnknownSlotIDRepeatedly|AllocateBerthingStillWorksAfterUnknownSlotID)$" -count=1 -v`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
