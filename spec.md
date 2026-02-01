# CloudTemp Monitor - MVP Specification

## 1. 项目背景与目标

### 1.1 项目背景

CloudTemp Monitor 是一个用于学习和实践云原生前后端开发的最小可用产品（MVP），基于 AWS IoT Core + Lambda + S3 构建数据链路，采用前后端分离、API 驱动的方式实现温度监控与报警展示。

### 1.2 项目目标

- 使用 React + TypeScript 构建前端单页应用
- 使用 Go + Gin 构建后端 REST API
- 使用 AWS IoT Thing Shadow 表达"当前状态"
- 使用 Amazon S3 存储历史数据与报警记录
- 支持多种部署方式（本地 / Lambda / 容器化）
- 作为可在简历和面试中完整讲解的工程型项目

## 2. 技术栈

### 2.1 前端

- React + TypeScript
- Vite
- UI: Tailwind CSS
- 图表: Recharts
- HTTP: axios
- 状态管理: Zustand

### 2.2 后端

- Golang
- 框架: Gin
- AWS SDK: aws-sdk-go-v2
- 日志: zap

### 2.3 云服务（AWS）

- AWS IoT Core (MQTT + Thing Shadow)
- AWS Lambda (Go runtime)
- Amazon S3 (历史数据、报警数据)
- IAM (最小权限原则)
- CloudWatch (日志)

## 3. 系统架构

```
[设备 / 模拟程序]
   |
   | MQTT publish（每 10 秒）
   v
AWS IoT Core
   ├─ Thing Shadow（current）
   └─ IoT Rule
        └─ Lambda（Go）
             ├─ 写 history 到 S3
             └─ 温度 > 30°C 写 alert 到 S3
                  |
                  v
Go Backend（Gin）
   ├─ /api/temperature/current
   ├─ /api/temperature/history
   └─ /api/alerts
        |
        v
React Frontend
```

## 4. 数据建模

### 4.1 current（当前温度）——Thing Shadow

使用 state.reported 保存最新温度

```json
{
  "state": {
    "reported": {
      "temperature": 28.5,
      "timestamp": "2026-01-28T11:05:00Z"
    }
  }
}
```

### 4.2 history / alerts —— Amazon S3

Key 设计：

```
s3://cloudtemp-monitor/
├── history/YYYY/MM/DD/HH/temp-<timestamp>.json
└── alerts/YYYY/MM/DD/alert-<timestamp>.json
```

## 5. API 设计

### GET /api/temperature/current

数据源：IoT Thing Shadow

Response:

```json
{
  "temp": "28.5",
  "timestamp": "2026-01-28T11:05:00Z"
}
```

### GET /api/temperature/history?limit=360

数据源：S3 history

规则：
- 默认 limit=360
- 最大 limit=1000
- 按时间升序返回（适合画图）

Response:

```json
[
  { "temp": 27.8, "timestamp": "2026-01-28T10:05:00Z" },
  { "temp": 28.0, "timestamp": "2026-01-28T10:05:10Z" }
]
```

### GET /api/alerts?limit=100

数据源：S3 alerts

Response:

```json
[
  { "temp": 31.2, "timestamp": "2026-01-28T11:05:30Z" }
]
```

## 6. 前端功能

- Dashboard 页面
- 当前温度（大字号）
- 最近 1 小时温度曲线（10 秒一笔）
- 报警列表（温度 > 30°C 高亮）
- 自动刷新（10 秒）
- 错误提示 / Loading 状态

## 7. 非功能需求

- 响应时间：< 200ms
- CORS：允许前端访问
- 日志：记录 API 请求与 AWS 调用错误
- 错误返回：`{ "error": "error message" }`

## 8. AWS 资源清单（MVP）

### 8.1 IoT Core

- Thing: `cloudtemp-thing`
- Topic: `home/temperature`
- Thing Shadow: 用于 current

### 8.2 IoT Rule

- 监听 `home/temperature`
- 触发 Lambda

### 8.3 Lambda (Go)

- 写 history / alerts 到 S3
- 判断报警阈值：temp > 30

### 8.4 IAM (最小权限)

- Lambda: `s3:PutObject`
- Backend: `iot:GetThingShadow`, `s3:GetObject`, `s3:ListObjectsV2`

## 9. 部署方式

### 9.1 本地模式

- Gin 直接监听端口
- 前端 Vite dev proxy

### 9.2 AWS Lambda 模式

- Gin + Lambda adapter
- API Gateway 触发

### 9.3 容器化模式

- Dockerfile 构建 Go 二进制
- 可部署至 ECS / EKS / 任意 K8s

## 10. 开发顺序建议

1. 后端 Gin + mock API
2. 前端 Dashboard
3. IoT Thing + Shadow (current)
4. IoT Rule + Lambda + S3 (history / alerts)
5. 接入真实 AWS
6. 优化 UI / 日志 / 错误处理

## 11. 后续演进（非 MVP）

- 使用 DynamoDB / Timestream 替换 S3 history
- JWT 鉴权
- WebSocket / SSE 实时推送
- 多设备、多 Thing 支持
