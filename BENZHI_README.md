基于 Go 实现的 CraneFleet 塔吊机群防碰撞与吊装控制平台项目，一款后端服务，完成机群防碰撞区管理、回转/变幅/起升联锁与大风停机控制。

## 构建

本仓库使用 Go 1.23 与 vendor 离线依赖构建，无需外网。

```text
go build -mod=vendor ./...
```

## 运行

```text
go run -mod=vendor ./cmd/server
```

服务默认监听 8080 端口，控制台页面与 API 使用同一端口：

- 页面：http://localhost:8080/
- 状态接口：GET /api/state
- 分区接口：GET /api/zone/state
- 机群放线：POST /api/cluster/survey
- 回转启动：POST /api/slew/start
- 大风告警：POST /api/wind/alarm
- 指令入口：POST /api/crane/command
- 审计查询：GET /api/audit

可通过环境变量 PORT、DATA_DIR、WEB_ROOT 调整监听端口、数据目录与前端目录。
