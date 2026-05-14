# Hospital demo（演示）

默认使用 **SQLite** 持久化业务数据与会话；也可切回纯内存模式。更完整的架构、角色与 Seed API 说明见 [docs/SYSTEM.md](docs/SYSTEM.md)。

## 环境

- Go **1.22+**（以 `go.mod` 为准）

## 运行命令

```bash
export HOSPITAL_BOOTSTRAP_USER=admin
export HOSPITAL_BOOTSTRAP_PASSWORD=ChangeMe123

# 可选：开启 Seed API（`/api/v1/seed/*`）及 scripts/seed_faker.rb
export HOSPITAL_SEED_KEY=dev-seed-secret

go run ./cmd/hospital
```

- **配置（Viper）**：优先级为 **命令行参数 > 环境变量 > 配置文件 > 内置默认值**。默认尝试 `./hospital.yaml` 等及 `./config/hospital.*`；若均不存在，会**自动尝试** `./hospital.example.yaml`、`./config/hospital.example.yaml`（便于直接沿用示例文件）。也可用 `-c` / `--config` 或 **`HOSPITAL_CONFIG`** 指定路径。示例模板：**`hospital.example.yaml`**（可复制为 `hospital.yaml` 以优先于 example）。
  - 常用 flags：`--bootstrap-user`、`--bootstrap-password`、`--seed-key`、`--db`、`--store`、`--addr`、`--log-level` 等；完整列表：`go run ./cmd/hospital --help`。
  - 配置文件键名：`addr`、`bootstrap_user`、`bootstrap_password`、`seed_key`、`db`、`store`、`log_level`、`log_file`、`log_color`。
- **存储**
  - 默认：`data/hospital.db`（可按上表用配置/环境/flags 覆盖）
  - `HOSPITAL_DB`：数据库文件路径
  - `HOSPITAL_STORE=memory`：纯内存（重启清空）
- 默认监听 **`http://127.0.0.1:8080`**（仅本机 IPv4；也可使用 `http://localhost:8080`）。
- 覆盖监听地址： `export ADDR=:3000` 后再启动。

编译为可执行文件：

```bash
go build -o hospital ./cmd/hospital
./hospital
```

## 访问链接

以下默认端口为 **8080**；若修改了 `ADDR`，请替换路径中的主机或端口。

| 说明 | 链接 |
|------|------|
| 首页（游客可查看科室 / 医生 / 护士目录） | http://127.0.0.1:8080/ |
| 登录 | http://127.0.0.1:8080/login |
| 登录后入口（按角色跳转） | http://127.0.0.1:8080/app |
| 管理端（admin） | http://127.0.0.1:8080/app/admin |
| 医生端 | http://127.0.0.1:8080/app/doctor |
| 护士端 | http://127.0.0.1:8080/app/nurse |
| 患者端 | http://127.0.0.1:8080/app/patient |
| 健康检查 JSON | http://127.0.0.1:8080/api/v1/health |
| 科室列表 JSON | http://127.0.0.1:8080/api/v1/departments |
| 医生列表 JSON | http://127.0.0.1:8080/api/v1/doctors |
| 护士列表 JSON | http://127.0.0.1:8080/api/v1/nurses |

使用上面导出的 bootstrap 账号登录后，从 `/app` 或各角色 URL 进入对应工作台。

## 可选：Ruby + Faker 造数

需 **Ruby 2.7+**（推荐 Homebrew / rbenv；macOS 自带 Ruby 常为 2.6，需升级）。若 `bundle exec` 报错混用了系统自带 Ruby，请先 `export PATH="/opt/homebrew/opt/ruby/bin:$PATH"`（路径以本机 Homebrew 为准）。已设置与环境一致的 `HOSPITAL_SEED_KEY`：

```bash
cd scripts && bundle install && bundle exec ruby seed_faker.rb
```

（在项目根目录可：`BUNDLE_GEMFILE=scripts/Gemfile bundle install` 后 `BUNDLE_GEMFILE=scripts/Gemfile bundle exec ruby scripts/seed_faker.rb`。）

细节见 [docs/SYSTEM.md](docs/SYSTEM.md) 第 6 节。
