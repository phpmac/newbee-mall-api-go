# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

本项目是 [newbee-mall-api](https://github.com/newbee-ltd/newbee-mall-api) (Spring Boot 电商系统) 的 Go 语言移植版本, 技术栈为 Go 1.17 + Gin + GORM + MySQL.

## 常用命令

```bash
# 安装依赖
go generate

# 编译
go build -o server main.go

# 运行
./server

# 运行测试
go test ./...

# 运行单个包的测试
go test ./service/mall/...
```

## 架构概览

### 请求处理流程 (4层)

```
Router (路由定义) -> API (HTTP处理) -> Service (业务逻辑) -> Model (GORM 数据模型)
```

### 目录结构

| 目录 | 职责 |
|------|------|
| `router/` | 路由分组定义, 拆分为 `manage`(后台管理)与 `mall`(前台商城) |
| `api/v1/` | HTTP 请求处理器, 负责参数绑定/校验/调用 service |
| `service/` | 业务逻辑层, 包含数据库查询和业务规则 |
| `model/` | GORM 模型 + request/response DTO + 公共类型(枚举/JSON时间/响应格式) |
| `middleware/` | CORS 跨域 / JWT Token 认证 / TLS |
| `initialize/` | 启动初始化: 路由注册 Router / 数据库连接 GORM |
| `core/` | Viper 配置加载 / Zap 日志初始化 / HTTP 服务启动 |
| `global/` | 全局单例: `GVA_DB`(DB连接), `GVA_VP`(Viper), `GVA_LOG`(Zap), `GVA_CONFIG`(配置) |
| `config/` | 配置结构体定义(与 config.yaml 对应) |
| `utils/` | 工具函数: 验证器/文件上传/MD5/日志轮转 |
| `static-files/` | SQL 迁移文件和示例图片 |

### 路由分组

两个主要路由组, 对应不同的前端项目:

- **`manage-api/v1`** — 后台管理系统 (vue3-admin), 使用 `AdminJWTAuth()` 中间件
- **`api/v1`** — 前台商城 (newbee-mall-vue3-app), 使用 `UserJWTAuth()` 中间件

未登录接口(注册/登录)放在 `api/v1` 组内但**不使用** JWT 中间件.

### 依赖注入模式

采用 **包级变量 + enter.go 文件** 模式实现依赖注入, 不使用 DI 框架:

1. `service/enter.go` 声明 `ServiceGroupApp` 变量, 聚合所有 Service
2. `api/v1/mall/enter.go` 通过 `service.ServiceGroupApp.MallServiceGroup.XxxService` 获取 Service 引用
3. `router/mall/mall_user.go` 通过 `v1.ApiGroupApp.MallApiGroup.XxxApi` 获取 API 引用

每个子包有一个 `enter.go` 文件作为聚合出口, 同时定义包级 service 变量供 API 层使用.

### Token 认证

采用数据库存储的 Token 机制(非标准 JWT):

- 登录时生成 Token (纳秒时间戳 + 用户ID + 随机码的 MD5)
- Token 48 小时过期
- `middleware/jwt.go` 提供 `AdminJWTAuth()` (后台) 和 `UserJWTAuth()` (前台) 两个 Gin 中间件
- `mall_user_token` 和 `manage_admin_user_token` 两张表存储 Token

### 统一响应格式

`model/common/response/response.go` 定义:

```go
type Response struct {
    ResultCode int         `json:"resultCode"`
    Data       interface{} `json:"data"`
    Msg        string      `json:"message"`
}
```

状态码: `200`(成功), `416`(未登录), `500`(错误). 所有成功/失败响应均通过 `response.Result()` 系列函数构建.

### 数据验证

`utils/verify.go` 定义验证规则函数(如 `MallUserRegisterVerify`), API 层调用 `utils.Verify(req, 规则函数)` 进行入参校验. `utils/validator.go` 提供底层验证器实现.
