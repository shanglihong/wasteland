# 前端自动化部署指南

**部署链路**：`git push main` -> GitHub Actions（拉取私有配置仓库 `frontend/config.yaml` -> 通用平铺并自动补 `VITE_` 前缀 -> `npm ci && npm run build`）-> `rsync` over SSH -> 阿里云宝塔 Nginx 站点目录。

工作流配置见 [deploy-frontend.yml](../../.github/workflows/deploy-frontend.yml)。

## 1. 服务器配置（阿里云轻量服务器 + 宝塔）

1. **安装软件**：宝塔「软件商店」安装 Nginx；终端安装 `rsync`：
   ```bash
   yum install -y rsync   # CentOS / Alibaba Cloud Linux
   apt install -y rsync   # Ubuntu / Debian
   ```
2. **创建站点**：宝塔「网站」新建 HTML 项目（或 PHP 纯静态站点），记录根目录（如 `/www/wwwroot/wasteland`），阿里云防火墙放行 `22`、`80` 端口。
3. **SPA 路由兜底**：站点「设置 -> 伪静态」添加：
   ```nginx
   location / {
       try_files $uri $uri/ /index.html;
   }
   ```
4. **SSH 部署密钥**：
   ```bash
   ssh-keygen -t ed25519 -f ~/.ssh/github_actions_wasteland -N "" -C "github-actions"
   cat ~/.ssh/github_actions_wasteland.pub >> ~/.ssh/authorized_keys
   chmod 700 ~/.ssh && chmod 600 ~/.ssh/authorized_keys
   cat ~/.ssh/github_actions_wasteland
   ```

## 2. GitHub Secrets 与 Variables 配置

### 2.1 部署凭据（Secrets）

在 `Settings -> Secrets and variables -> Actions -> Secrets` 添加：

| Secret | 说明 |
| :--- | :--- |
| `SERVER_HOST` | 服务器公网 IP |
| `SERVER_USER` | SSH 用户名（通常 `root`） |
| `SERVER_PORT` | SSH 端口（默认 `22`） |
| `SERVER_SSH_KEY` | 上一步生成的私钥全文 |

### 2.2 私有配置仓库与 YAML 构建参数

前端线上构建参数统一维护在私有配置仓库的 `frontend/config.yaml` 中，由 [deploy-frontend.yml](../../.github/workflows/deploy-frontend.yml) 在构建阶段通过 SSH Deploy Key 拉取后，**不做字段定制映射，直接按路径通用平铺为大写环境变量并自动补 `VITE_` 前缀**（已带 `VITE_` 前缀时不重复添加，例如 `app.title` 生成 `VITE_APP_TITLE`）。

1. **私有配置仓库 `frontend/config.yaml` 示例**（仅放前端公开配置，不要在此文件中存放后端密钥；飞书登录参数已统一收敛在后端 `backend/config.yaml`）：
   ```yaml
   # 按需添加前端构建期公开参数，例如：
   # app:
   #   title: Wasteland
   ```

2. **生成专用只读 SSH Deploy Key**（本地终端执行一次即可，与服务器部署密钥相互独立）：
   ```bash
   ssh-keygen -t ed25519 -f ~/.ssh/github_actions_config_repo -N "" -C "github-actions-config"
   cat ~/.ssh/github_actions_config_repo.pub   # 复制公钥 -> 私有配置仓库 Settings -> Deploy keys（不勾选 Allow write access）
   cat ~/.ssh/github_actions_config_repo       # 复制私钥 -> 当前代码仓库 Secret: CONFIG_REPO_SSH_KEY
   ```

3. **在当前代码仓库 `Settings -> Secrets and variables -> Actions` 添加**：

| 名称 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `DEPLOY_PATH_FRONTEND` | Variable | 是 | 宝塔前端站点根目录（例如 `/www/wwwroot/wasteland`） |
| `CONFIG_REPO` | Variable（或 Secret） | 是 | 私有配置仓库全名，格式 `owner/repo`（例如 `shanglihong/wasteland-config`） |
| `CONFIG_REPO_SSH_KEY` | Secret | 是 | 上一步生成的只读 Deploy Key 私钥全文 |
| `CONFIG_FILE_PATH` | Variable（或 Secret） | 否 | YAML 文件在私有配置仓库中的相对路径，不填默认 `frontend/config.yaml` |

4. **通用平铺规则与示例**（变量说明见 [.env.example](../../frontend/.env.example)）：

> 飞书扫码登录的 `app_id`、`app_secret`、`authorize_url` 与 `allowed_redirect_uris`（`/api/auth/lark/callback`）已统一收敛至后端配置，前端不再需要配置 `VITE_FEISHU_*` 环境变量。
> 后续在 `frontend/config.yaml` 新增任意前端配置（例如 `api.base_url` -> `VITE_API_BASE_URL`），无需修改工作流或 `vite.config.ts`。
> 本地开发调试配置仍放在 `frontend/.env.development.local`（仅 `npm run dev` 生效，不会污染 `npm run build` 生产产物）；本地如需打包验证生产配置，可使用 `frontend/.env.production.local`。
> 修改私有配置仓库的 `frontend/config.yaml` 后，到当前仓库 `Actions -> Deploy Frontend -> Run workflow` 手动触发一次即可同步生效。

## 3. 常见问题

| 现象 | 处理 |
| :--- | :--- |
| `rsync` 返回 `exit code 12` | 服务器未装 `rsync` 或 `DEPLOY_PATH_FRONTEND` 不存在；安装后在 Actions 点 Re-run |
| 浏览器提示“意外终止了连接” | 未配 SSL 证书时需用 `http://` 访问；若大陆 80 端口受限则改用非 80 端口并放行防火墙 |
| `Permission denied (publickey)` | 若发生在上传阶段，检查 `SERVER_SSH_KEY` 及服务器 `~/.ssh/authorized_keys`（权限 `600`）；若发生在拉取私有配置仓库阶段，检查公钥是否已添加到私有配置仓库的 Deploy keys 且 `CONFIG_REPO_SSH_KEY` 为对应私钥全文 |
| `Config file not found` / `No configuration entries found` | 检查 `CONFIG_REPO`（格式 `owner/repo`）、`CONFIG_FILE_PATH`（默认 `frontend/config.yaml`）及 YAML 内容是否非空 |
