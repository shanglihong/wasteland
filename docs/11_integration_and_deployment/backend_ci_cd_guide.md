# 后端自动化部署与配置指南

**部署链路**：`git push main` (`backend/**`) -> GitHub Actions（拉取私有配置仓库 `backend/config.yaml` + 校验 YAML -> `go vet` + `go test` + 静态交叉编译 `linux/amd64`） -> `rsync` over SSH 上传配置与二进制 -> 自动创建目录并同步 `systemd` 守护进程 -> 原子替换并重启 -> `/health/ready` 探针验收（失败自动回滚配置与旧二进制）。

工作流配置见 [deploy-backend.yml](../../.github/workflows/deploy-backend.yml)，本地开发默认配置见 [backend/config.dev.yaml](../../backend/config.dev.yaml)。

---

## 1. 宝塔面板一次性配置（无需 SSH 终端）

假设已完成 [前端自动化部署指南](./frontend_ci_cd_guide.md) 中的 `rsync`、服务器 SSH 密钥及私有配置仓库 Deploy Key 配置。

### 1.1 安装并初始化 MySQL 与 Redis

1. **安装服务**：在宝塔「软件商店」安装 **MySQL（推荐 8.0）** 与 **Redis**。
2. **创建数据库与专用账号**（避免线上使用 `root` 或空密码）：
   - 在宝塔「数据库 -> MySQL -> 添加数据库」创建数据库 `wasteland`（字符集 `utf8mb4`），记录专用用户名与密码（例如 `wasteland`）。
   - 保持 MySQL 仅监听本机 `127.0.0.1:3306`，不要对公网放行 `3306`。
3. **配置 Redis 鉴权**：
   - 在宝塔「软件商店 -> Redis -> 设置 -> 性能调整」设置强密码（`requirepass`），确认绑定地址 `bind` 为 `127.0.0.1`，端口 `6379`，不要对公网放行 `6379`。

### 1.2 配置宝塔 Nginx 同域反向代理

在宝塔「网站 -> 对应前端站点 -> 设置 -> 配置文件」中，将以下 `location` 块添加到 `location /`（SPA 路由兜底）**之前**：

```nginx
    # 局域网互传 WebSocket 信令反代（精确匹配优先于 /api/）
    location = /api/lan-transfer/ws {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_connect_timeout 5s;
        proxy_send_timeout 120s;
        proxy_read_timeout 120s;
    }

    # 后端业务 API 反向代理（使用 ^~ 避免被静态资源正则规则拦截）
    location ^~ /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_connect_timeout 5s;
        proxy_send_timeout 30s;
        proxy_read_timeout 30s;
    }

    # 后端健康探针反向代理（可选；若仅需内网拨测可不对外暴露）
    location ^~ /health/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
```

> 注意：
> - `proxy_pass http://127.0.0.1:8080;` 末尾**不要**加 `/`，以完整透传 `/api/...` 和 `/health/...` 原始路径。
> - **严禁**将 `/schedulers/` 暴露至公网 Nginx 反代，所有定时任务刷新入口仅允许本机或内网调用。
> - 保存后宝塔会自动重载 Nginx，无需在阿里云防火墙放行 `8080` 端口。
> - 当前后端采用单实例部署假设（定时刷新互斥锁为进程内锁，Snowflake 节点 ID 固定）；若未来需要多副本横向扩展，需另行引入分布式锁与可配置节点 ID。

### 1.3 执行数据库迁移脚本

首次部署或存在新增迁移脚本时，按编号顺序在目标库 `wasteland` 中执行 `backend/migrations/` 下全部 SQL 脚本：

```bash
mysql -u wasteland -p wasteland < backend/migrations/000001_create_users_tables.sql
mysql -u wasteland -p wasteland < backend/migrations/000002_create_user_credentials_table.sql
mysql -u wasteland -p wasteland < backend/migrations/000003_create_user_preferences_table.sql
mysql -u wasteland -p wasteland < backend/migrations/000004_add_user_credentials_provider_index.sql
```

---

## 2. 私有配置仓库维护 `backend/config.yaml`

在私有配置仓库（例如 `shanglihong/wasteland-config`）中新建 `backend/config.yaml`（完整字段及默认值见 [backend/config.dev.yaml](../../backend/config.dev.yaml)）：

```yaml
app:
  host: 127.0.0.1
  port: 8080
  mode: release
  trusted_proxies:
    - "127.0.0.1"
  shutdown_timeout: 10s
  health_timeout: 3s

mysql:
  host: 127.0.0.1
  port: 3306
  user: wasteland
  password: "请替换为真实MySQL密码"
  database: wasteland
  connect_timeout: 5s
  read_timeout: 5s
  write_timeout: 5s
  max_idle_conns: 10
  max_open_conns: 50
  conn_max_lifetime: 30m
  conn_max_idle_time: 10m
  log_level: warn

redis:
  host: 127.0.0.1
  port: 6379
  username: ""
  password: "请替换为真实Redis密码"
  db: 0
  pool_size: 20
  min_idle_conns: 5
  dial_timeout: 5s
  read_timeout: 3s
  write_timeout: 3s

auth:
  cookie_name: wasteland_session
  cookie_secure: true           # release 模式强制为 true（仅限 HTTPS）
  session_ttl: 168h
  session_key_prefix: "wasteland:auth:session:"
  feishu:
    app_id: "请替换为飞书AppID"
    app_secret: "请替换为飞书AppSecret"
    authorize_url: "https://passport.feishu.cn/suite/passport/oauth/authorize"
    token_url: "https://passport.feishu.cn/suite/passport/oauth/token"
    user_info_url: "https://passport.feishu.cn/suite/passport/userinfo"
    allowed_redirect_uris:
      - "https://你的线上域名/api/auth/lark/callback"
    http_timeout: 6s

user:
  secret_key: "请替换为强随机密钥"

scheduler:
  http_token: "请替换为随机定时任务令牌"

weread:
  gateway_url: "https://i.weread.qq.com/api/agent/gateway"
  skill_version: "1.0.2"
  http_timeout: 5s

hot_topic:
  http_timeout: 8s
  max_items_per_category: 8
  snapshot_ttl: 24h
  source_cache_ttl: 6h
  key_prefix: "wasteland:hot_topics:"

reading:
  rank:
    http_timeout: 10s
    max_items_per_category: 8
    snapshot_ttl: 24h
    source_cache_ttl: 6h
    key_prefix: "wasteland:reading:ranks:"
  progress:
    active_window_days: 30
    max_items: 5
    candidate_limit: 20
    snapshot_ttl: 72h
    book_concurrency: 5
    user_concurrency: 3
    key_prefix: "wasteland:reading:progress:"
```

> `app.mode: release` 模式下，后端启动校验会强制要求 `auth.cookie_secure: true`；`scheduler.http_token` 为空时定时任务入口不做鉴权，务必确保 Nginx 不对公网反代 `/schedulers/`；部署时工作流会自动将该文件同步为服务器上的 `${BACKEND_DEPLOY_PATH}/config.yaml`（权限 `600`），并自动创建及启用 `systemd` 守护进程。

---

## 3. GitHub Secrets 与 Variables 配置

### 3.1 直接复用的已有配置（无需重复添加）

- **服务器 SSH 凭据**：`SERVER_HOST`、`SERVER_USER`、`SERVER_PORT`、`SERVER_SSH_KEY`
- **私有配置仓库凭据**：`CONFIG_REPO`、`CONFIG_REPO_SSH_KEY`

### 3.2 后端新增配置

在当前仓库 `Settings -> Secrets and variables -> Actions` 添加：

| 名称 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `BACKEND_DEPLOY_PATH` | Secret（或 Variable） | 是 | 后端部署目录，与前端 `DEPLOY_PATH_FRONTEND` 隔离，例如 `/www/wwwroot/wasteland-backend` |
| `BACKEND_CONFIG_FILE_PATH` | Variable（或 Secret） | 否 | 后端配置在私有仓库中的相对路径，不填默认 `backend/config.yaml` |
| `BACKEND_SERVICE_NAME` | Variable | 否 | `systemd` 服务名，不填默认 `wasteland-backend` |
| `BACKEND_SERVICE_USER` | Variable | 否 | 推荐配置为专用无登录系统用户（如 `wasteland`），用于以最小权限运行后端进程并限定 `config.yaml` 属主 |
| `BACKEND_SERVICE_GROUP` | Variable | 否 | 与 `BACKEND_SERVICE_USER` 配套的系统用户组，不填默认与 `BACKEND_SERVICE_USER` 同名 |
| `SERVER_HOST_KEY` | Secret（或 Variable） | 推荐 | 目标服务器 SSH 公钥（通过 `ssh-keyscan -p <port> <host>` 获取），配置后工作流强制启用 `StrictHostKeyChecking=yes` |

---

## 4. 首次部署、日常运维与验收

### 4.1 触发部署

- 自动触发：合并或推送改动到 `main` 分支且涉及 `backend/**` 时自动执行。
- 手动触发：在私有配置仓库更新 `backend/config.yaml` 后，到当前仓库 `Actions -> Deploy Backend -> Run workflow` 手动触发一次即可同步配置并重启生效。

### 4.2 服务器验收与常用运维命令

```bash
# 查看守护进程状态
systemctl status wasteland-backend

# 实时查看后端日志
journalctl -u wasteland-backend -f

# 查看最近 100 行日志
journalctl -u wasteland-backend -n 100 --no-pager

# 本机验证存活与就绪探针（验证 MySQL + Redis 双连通）
curl -i http://127.0.0.1:8080/health/live
curl -i http://127.0.0.1:8080/health/ready
```

### 4.2.1 本机定时刷新任务（Cron 示例）

通过服务器本机 `crontab` 或宝塔计划任务定期触发快照刷新（始终请求 `127.0.0.1:8080` 并携带 `X-Scheduler-Token`）：

```bash
# 每 30 分钟刷新热点榜单快照
*/30 * * * * curl -fsS -X POST -H "X-Scheduler-Token: <你的令牌>" http://127.0.0.1:8080/schedulers/hot-topics/refresh >/dev/null

# 每 2 小时刷新阅读榜单快照
0 */2 * * * curl -fsS -X POST -H "X-Scheduler-Token: <你的令牌>" http://127.0.0.1:8080/schedulers/reading/ranks/refresh >/dev/null

# 每 1 小时刷新用户个人阅读进度快照
15 * * * * curl -fsS -X POST -H "X-Scheduler-Token: <你的令牌>" http://127.0.0.1:8080/schedulers/reading/progress/refresh >/dev/null
```

### 4.3 手动回滚

每次发布前，工作流会自动将上一版二进制和配置备份为 `wasteland-backend.bak` 与 `config.yaml.bak`；若发布后发现业务异常，可在服务器快速回滚：

```bash
cd /www/wwwroot/wasteland-backend
mv -f config.yaml.bak config.yaml && chmod 600 config.yaml
mv -f wasteland-backend.bak wasteland-backend
systemctl restart wasteland-backend
curl -i http://127.0.0.1:8080/health/ready
```

---

## 5. 常见问题

| 现象 | 原因与处理 |
| :--- | :--- |
| Action 报错 `Backend config file not found` | 检查私有配置仓库中是否存在 `backend/config.yaml`，以及 `CONFIG_REPO`、`BACKEND_CONFIG_FILE_PATH` 是否配置正确 |
| Action 在健康检查阶段超时并触发回滚 | 查看 Action 日志中打印的 `journalctl` 输出，常见原因为 `backend/config.yaml` 中 MySQL/Redis 密码错误、库未创建或服务未启动 |
| 通过域名访问 `/api/...` 返回 `502 Bad Gateway` | 后端未启动或端口不一致；执行 `systemctl status wasteland-backend` 并核对 `config.yaml` 的 `app.port` 与 Nginx `proxy_pass` 端口是否一致 |
| 通过域名访问 `/api/...` 返回前端 `index.html` 或 `404` | 检查 Nginx 配置中 `location ^~ /api/` 是否写在 `location /`（SPA 兜底）之前，并确认使用了 `^~` 前缀修饰符 |
| 本地开发调试 | 在 `backend/` 目录直接执行 `go run ./src/main` 即可自动加载 `config.dev.yaml`；若本机 MySQL/Redis 有私人密码，新建 `backend/config.local.yaml` 仅填写需覆盖的字段即可（已被 `.gitignore` 忽略） |
