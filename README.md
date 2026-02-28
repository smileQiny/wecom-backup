# 飞牛应用框架（企业微信备份）

这是一个可直接扩展的飞牛应用骨架，后端已切换为 Go，已包含：

- 飞牛应用基础文件：`manifest`、`cmd/main`、`config/*`、`wizard/*`
- Docker 运行层：`docker/docker-compose.yml`
- Go 模块化服务层：配置、同步任务、回调入口、状态存储

## 目录结构

```text
.
├── manifest
├── cmd/main
├── config/
│   ├── privilege
│   └── resource
├── wizard/
│   ├── install.json
│   └── config.json
├── docker/
│   ├── docker-compose.yml
│   └── .env.example
├── app/
│   ├── Dockerfile
│   ├── go.mod
│   ├── cmd/server/main.go
│   └── internal/
│       ├── config/config.go
│       ├── httpapi/server.go
│       ├── jobs/sync.go
│       ├── state/store.go
│       └── wecom/client.go
└── scripts/
    ├── check-structure.sh
    ├── dev-up.sh
    └── dev-down.sh
```

## 快速启动

```bash
cp docker/.env.example docker/.env
./scripts/dev-up.sh
./cmd/main status
```

停止：

```bash
./scripts/dev-down.sh
```

## 当前可用接口（框架态）

- `GET /healthz`：健康检查
- `GET /api/v1/system/info`：应用与同步状态
- `POST /api/v1/sync/trigger`：触发一次同步占位任务
- `POST /api/v1/wecom/callback`：企业微信回调占位入口

## 本地自检

```bash
./scripts/check-structure.sh
cd app
gofmt -w ./cmd ./internal
go test ./...
go build ./cmd/server
```

本机直接运行（不走 Docker）时，建议指定数据目录：

```bash
cd app
APP_ENV=debug DATA_DIR=../data PORT=18080 go run ./cmd/server
```

## 打包（fnpack）

推荐直接用脚本：

```bash
./scripts/pack.sh
```

如果提示 `fnpack: command not found`，先安装 CLI（macOS 示例）：

```bash
# Apple Silicon (arm64)
curl -L "https://download.hostlink.com.hk/fnosdev/fnpack/fnpack-v1.0.7-darwin-arm64" -o ~/.local/bin/fnpack \
  && chmod +x ~/.local/bin/fnpack

# Intel (amd64)
curl -L "https://download.hostlink.com.hk/fnosdev/fnpack/fnpack-v1.0.7-darwin-amd64" -o ~/.local/bin/fnpack \
  && chmod +x ~/.local/bin/fnpack
```

校验：

```bash
fnpack --version
```

## 下一步建议

1. 在 `internal/wecom/client.go` 接入真实企业微信 API。
2. 在 `internal/httpapi/server.go` 的 callback 路由增加签名校验与 AES 解密。
3. 引入数据库（SQLite/PostgreSQL）替代当前状态文件。
4. 将同步任务改为队列/worker（支持重试与限流）。

## 注意

- 当前 `manifest/config/*/wizard/*` 是可运行脚手架定义。
- 在 `fnpack build` 前，请按你当前飞牛 SDK 版本核对字段规范并微调。
