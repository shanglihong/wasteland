# 前端自动化部署指南

**部署链路**：`git push main` -> GitHub Actions (`npm ci && npm run build`) -> `rsync` over SSH -> 阿里云宝塔 Nginx 站点目录。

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

## 2. GitHub Secrets 配置

在 `Settings -> Secrets and variables -> Actions` 添加：

| Secret | 说明 |
| :--- | :--- |
| `SERVER_HOST` | 服务器公网 IP |
| `SERVER_USER` | SSH 用户名（通常 `root`） |
| `SERVER_PORT` | SSH 端口（默认 `22`） |
| `SERVER_SSH_KEY` | 上一步生成的私钥全文 |
| `DEPLOY_PATH` | 宝塔站点根目录 |

## 3. 常见问题

| 现象 | 处理 |
| :--- | :--- |
| `rsync` 返回 `exit code 12` | 服务器未装 `rsync` 或 `DEPLOY_PATH` 不存在；安装后在 Actions 点 Re-run |
| 浏览器提示“意外终止了连接” | 未配 SSL 证书时需用 `http://` 访问；若大陆 80 端口受限则改用非 80 端口并放行防火墙 |
| `Permission denied (publickey)` | 检查 `SERVER_SSH_KEY` 是否完整，确认 `~/.ssh/authorized_keys` 权限为 `600` |
