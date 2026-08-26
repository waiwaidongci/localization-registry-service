# Localization Registry Service

多租户本地化资源编译与分发服务。当前默认使用内存存储，接口已隔离为Repository、ObjectStore和EventBus，可替换为PostgreSQL、Redis、对象存储和消息总线。

## 运行

```bash
go run ./cmd/server
```

命令需在项目根目录执行，也可从任意目录运行`./scripts/run.sh`。配置文件为`configs/config.yaml`，`CONFIG_FILE`可选择其他YAML文件，环境变量`SERVER_ADDR`、`LOG_LEVEL`和`READY`会覆盖文件设置。默认监听`:8095`。

## API主流程

1. `POST /v1/tenants`创建租户。
2. `POST /v1/resources`创建资源包。
3. `POST /v1/resources/{id}/entries`写入消息条目。
4. `POST /v1/resources/{id}/compile`执行占位符、复数和术语校验。
5. `POST /v1/resources/{id}/publish`发布版本。
6. `GET /v1/resources/{id}/content`按ETag读取已发布JSON资源。

管理接口还提供`GET/PATCH/DELETE /v1/resources/{id}`、条目列表与删除、`/import`、`/export`，以及基于已发布内容快照的`POST /v1/resources/{id}/rollback`。

服务提供`/healthz`、`/readyz`和`/metrics`，收到SIGTERM后停止接收请求并等待后台worker退出。

## 目录与实现约束

代码按domain/application/adapter/infrastructure分层，依赖使用接口和构造函数注入。迁移、OpenAPI、部署和脚本位于顶层约定目录。非测试Go源码超过2000行；统计排除测试、生成代码、依赖和构建产物。
