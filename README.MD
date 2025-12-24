# GoFrame Template For SingleRepo

Quick Start:

- https://goframe.org/quick

## 本地环境

    1. 安装 golangci-lint
    2. 检查 golangci-lint version 版本
    3. 安装 golang-migrate
    4. 检查 migrate -version 版本

## cli

### 创建迁移文件

    GF_GCFG_FILE=config.local.yaml go run main.go migrate create -name=create_laboratory

### 执行迁移

    GF_GCFG_FILE=config.local.yaml go run main.go migrate up

### 回滚迁移

    GF_GCFG_FILE=config.local.yaml go run main.go migrate down

### 初始化 dao

    gf gen dao

### 自动生成 controller

这里需要先在 `api` 中写好对应 api 的类型声明再执行下面的命令

    gf gen ctrl

### 自动生成 service 接口

这里需要先在 `internal/logic/xxx/` 中写对应的逻辑代码，然后再执行下面的命令

    gf gen service

### 启动项目

    GF_GCFG_FILE=config.local.yaml gf run main.go

### 监听 job 并执行

    GF_GCFG_FILE=config.local.yaml go run main.go jobs

### 构建 enums

    gf gen enums

### golangci lint 格式化

    查看版本
    golangci-lint --version

    lint代码
    golangci-lint run

    格式化代码
    golangci-lint fmt
