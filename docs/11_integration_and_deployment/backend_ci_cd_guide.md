# 后端自动化部署与配置指南

**部署链路**：`git push main` (`backend/**`) -> GitHub Actions（`go vet` + `go test` + 静态交叉编译 `linux/amd64`） -> `rsync` over SSH 上传临时文件 -> 远端备份并原子替换二进制 -> `systemd` 重启 -> `/health/ready` 探针验收（失败自动回滚）。

工作流配置见 [deploy-backend.yml](../../.github/workflows/deploy-backend.yml)，环境变量定义见 [backend/.env.example](../../backend/.env.example)。

---

## 1. 服务器初始化配置（阿里云轻量服务器 + 宝塔）

假设已完成 [前端自动化部署指南](./frontend_ci_cd_guide.md) 中的 `rsync` 安装与 SSH 密钥配置，后端复用同一台服务器。

### 1.1 安装并初始化 MySQL 与 Redis

1. **安装服务**：在宝塔「软件商店」安装 **MySQL（推荐 8.0）** 与 **Redis**。
2. **创建数据库与专用账号**（避免线上使用 `root` 或空密码）：
   - 在宝塔「数据库 -> MySQL -> 添加数据库」创建数据库 `wasteland`（字符集 `utf8mb4`），并记录生成的专用用户名与密码（例如 `wasteland`）。
   - 保持 MySQL 仅监听本机 `127.0.0.1:3306`，不要对公网放行 `3306`。
3. **配置 Redis 鉴权**：
   - 在宝塔「软件商店 -> Redis -> 设置 -> 性能调整」设置强密码（`requirepass`），确认绑定地址 `bind` 为 `127.0.0.1`，端口 `6379`，不要对公网放行 `6379`。

### 1.2 创建部署目录与生产 `.env`

后端敏感配置持久化维护在服务器本地，不通过 Git 或 GitHub Secrets 覆盖：

```bash
mkdir -p /www/wwwroot/wasteland-backend
cat <<'EOF' > /www/wwwroot/wasteland-backend/.env
# 应用服务配置（仅监听本机回环，由宝塔 Nginx 同域反代）
APP_HOST=127.0.0.1
APP_PORT=8080
APP_MODE=release
APP_SHUTDOWN_TIMEOUT=10s
APP_HEALTH_TIMEOUT=3s

# MySQL 连接与连接池配置
MYSQL_HOST=127.0.0.1
MYSQL_PORT=3306
MYSQL_USER=wasteland
MYSQL_PASSWORD=请替换为真实MySQL密码
MYSQL_DATABASE=wasteland
MYSQL_CONNECT_TIMEOUT=5s
MYSQL_READ_TIMEOUT=5s
MYSQL_WRITE_TIMEOUT=5s
MYSQL_MAX_IDLE_CONNS=10
MYSQL_MAX_OPEN_CONNS=50
MYSQL_CONN_MAX_LIFETIME=30m
MYSQL_CONN_MAX_IDLE_TIME=10m
MYSQL_LOG_LEVEL=warn

# Redis 连接与连接池配置
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_USERNAME=
REDIS_PASSWORD=请替换为真实Redis密码
REDIS_DB=0
REDIS_POOL_SIZE=20
REDIS_MIN_IDLE_CONNS=5
REDIS_DIAL_TIMEOUT=5s
REDIS_READ_TIMEOUT=3s
REDIS_WRITE_TIMEOUT=3s
EOF

chmod 600 /www/wwwroot/wasteland-backend/.env
```

> 注意：`systemd` 的 `EnvironmentFile` 会按行解析 `.env`。若密码包含空格或 `#`、`$`, 建议用单引号包裹值（如 `MYSQL_PASSWORD='...'`）或避免在密码中使用这类字符。

### 1.3 配置 `systemd` 守护进程

写入 `/etc/systemd/system/wasteland-backend.service`：

```bash
cat <<'EOF' > /etc/systemd/system/wasteland-backend.service
[Unit]
Description=Wasteland Backend API Server
After=network-online.target mysqld.service redis.service
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=/www/wwwroot/wasteland-backend
EnvironmentFile=/www/wwwroot/wasteland-backend/.env
ExecStart=/www/wwwroot/wasteland-backend/wasteland-backend
Restart=on-failure
RestartSec=3
TimeoutStopSec=15
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable wasteland-backend
```

> 说明：
> - 后端进程已支持 `SIGTERM` 优雅停机（默认 `APP_SHUTDOWN_TIMEOUT=10s`），`TimeoutStopSec=15` 略大于应用停机超时，确保在途请求安全排空。
> - 此时尚未上传二进制，暂不需要手动 `systemctl start`，首次触发 GitHub Actions 时会自动上传并拉起服务。

### 1.4 配置宝塔 Nginx 同域反向代理

在宝塔「网站 -> 对应前端站点 -> 设置 -> 配置文件」中，将以下 `location` 块添加到 `location /`（SPA 路由兜底）**之前**：

```nginx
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
> - 保存后宝塔会自动重载 Nginx，无需在阿里云防火墙放行 `8080` 端口。

---

## 2. GitHub Secrets 与 Variables 配置

### 2.1 复用已有服务器凭据（Secrets）

后端工作流直接复用前端部署时已配置的 4 个 Secrets，无需重复添加：

- `SERVER_HOST`
- `SERVER_USER`
- `SERVER_PORT`
- `SERVER_SSH_KEY`

### 2.2 后端新增配置

在仓库 `Settings -> Secrets and variables -> Actions` 添加：

| 名称 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `BACKEND_DEPLOY_PATH` | Secret（或 Variable） | 是 | 后端部署目录，与前端 `DEPLOY_PATH` 隔离，例如 `/www/wwwroot/wasteland-backend` |
| `BACKEND_SERVICE_NAME` | Variable | 否 | `systemd` 服务名，不填则默认 `wasteland-backend` |

---

## 3. 首次部署与日常运维

### 3.1 触发部署

- 自动触发：合并或推送改动到 `main` 分支且涉及 `backend/**` 时自动执行。
- 手动触发：在 GitHub 仓库 `Actions -> Deploy Backend -> Run workflow` 手动发布。

### 3.2 常用运维命令

```bash
# 查看服务运行状态
systemctl status wasteland-backend

# 实时查看后端日志
journalctl -u wasteland-backend -f

# 查看最近 100 行日志
journalctl -u wasteland-backend -n 100 --no-pager

# 本机验证存活与就绪探针
curl -i http://127.0.0.1:8080/health/live
curl -i http://127.0.0.1:8080/health/ready
```

### 3.3 手动回滚

每次发布前，工作流会自动将上一版二进制备份为 `wasteland-backend.bak`；若发布后发现业务异常，可在服务器快速回滚：

```bash
cd /www/wwwroot/wasteland-backend
mv -f wasteland-backend.bak wasteland-backend
systemctl restart wasteland-backend
curl -i http://127.0.0.1:8080/health/ready
```

---

## 4. 常见问题

| 现象 | 原因与处理 |
| :--- | :--- |
| Action 报错 `.env does not exist` | 服务器尚未按 1.2 节创建 `${BACKEND_DEPLOY_PATH}/.env`，创建后重跑 Action 即可 |
| Action 在健康检查阶段超时并触发回滚 | 查看 Action 日志中打印的 `journalctl` 输出，最常见原因是 `.env` 中 MySQL/Redis 密码错误、库未创建或服务未启动 |
| `systemctl restart` 提示 `Unit wasteland-backend.service not found` | 尚未按 1.3 节创建 `systemd` 单元文件，或忘记执行 `systemctl daemon-reload` |
| 通过域名访问 `/api/...` 返回 `502 Bad Gateway` | 后端未启动或端口不一致；执行 `systemctl status wasteland-backend` 并核对 `.env` 的 `APP_PORT` 与 Nginx `proxy_pass` 端口是否一致 |
| 通过域名访问 `/api/...` 返回前端 `index.html` 或 `404` | 检查 Nginx 配置中 `location ^~ /api/` 是否写在 `location /`（SPA 兜底）之前，并确认使用了 `^~` 前缀修饰符 |
| 本地开发调试 | 复制 `backend/.env.example` 为 `backend/.env` 并填好本地 MySQL/Redis 配置，在 `backend/` 目录执行 `go run ./src/main`（`.env` 已被 `.gitignore` 忽略） |
