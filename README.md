# 电梯空调服务单管理系统

- B/S 架构
- 用于管理安装维护工单、报销单
- 支持基础 RBAC
- 支持 OCR 导入
- 支持附件管理

## 技术栈

### 前端

- Vue3 + Typescript + Vuetify

### 后端 (Java 实现)

- Spring Web MVC + Spring Security + Spring Data JPA + PostgreSQL + Redis
- 默认打包将依赖分离，而非 fat-jar，便于上传
- 使用 Java RapidOCR 实现 OCR

### 后端 (Go 实现)

- Fiber + Gorm + PostgreSQL + Redis
- 由于 Go 没有原生中文 OCR 库，采用 RapidOCR API 构建镜像远程调用

## 本地开发

1. 创建数据库，使用 `psql` 执行 `database/init_schema.sql` 初始化 schema
2. 修改后端开发配置文件中的数据库配置
    - go `backend-go/config/config.yaml`
    - java `backend-java/src/main/resources/application.yml`
3. 运行
    - go `cd backend-go && go run cmd/main.go`
    - java `cd backend-java && mvn spring-boot:run`

## 构建

- Java/Go/前端：`scripts/build.sh`，输出至 `dist`

> 构建脚本默认开启测试，依赖 Postgres 和 Redis 可用

## 部署

### 说明

- 使用 Docker Compose 部署
- 默认配置基于官方镜像挂载交付物形式，而非构建镜像，便于部署脚本使用 `rsync` 同步
- Go 后端默认不启动 OCR Server, 可在 `deploy/compose.yml` 取消注释以开启

### 前置条件

- 配置 `.env` 文件

| 环境变量 | 作用 | 必填 | 默认值 |
| - | - | - | - |
| JWT_SECRET | JWT 签名密钥，至少 32 字节 | 是 | |
| DB_PASSWORD | 数据库密码 | 是 | |
| DOMAIN | 域名 | 是 | |
| CA_EMAIL | 申请 CA 证书邮箱 | 是 | |
| DB_NAME | 数据库名称 | 否 | test |
| DB_USERNAME | 数据库用户名 | 否 | postgres |
| DEPLOY_BACKEND | 部署使用哪个后端实现 | 否 | go |
| DEPLOY_HOST | 部署服务器地址 | 脚本部署时必填 | |
| DEPLOY_USER | 部署服务器登录用户名 | 否 | root |
| DEPLOY_PATH | 服务器部署目录 | 否 | deploy |

> 不支持使用密码登录部署服务器，必须使用 SSH key

- 部署服务器安装 docker

### 脚本部署

执行 `scripts/deploy.sh`

## 运行

1. 执行 `scripts/build.sh` 脚本打包
2. `cd dist`
3. 执行 `docker compose -f compose.yml up -d`（Go）或 `docker compose -f compose-java.yml up -d`（Java）

> 若使用 `deploy.sh` 脚本部署则会自动拉起 docker compose

## 压力测试

`test` 下是基于 k6 的接口压测脚本，覆盖登录、服务单查询、统计与公司列表等接口，
运行方式与环境变量见 `test/README.md`。
