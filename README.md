# Tally（个人工作记录本）

自托管、单文件二进制的**个人工作控制面**：Go 1.24 `net/http` + 纯 Go SQLite（`modernc.org/sqlite`，零 CGO）+ 零外部 CDN 的离线嵌入式自适应 PWA 前端。

只管三件事：**此刻推进到哪了、怕忘的琐事与定时催办、去哪找资料的入口指针**。不吞并 Obsidian / GitHub / GitLab / PingCode / 网盘 / 图床中的任何文件。

## 核心特性
- **动态 5 列**：默认 `琐事 & 催办`、`现场反馈`、`推进中`、`以后再说`（折叠）、`已归档`（折叠）；列名、顺序、数量全部可在网页自由调整。
- **显式三分法（`kind`）**：
  - `quick`：琐事、人员催办、带待发正文的定时提醒（支持一键复制并归档、以及每天/工作日/每周/每月轻量重复）。
  - `issue`：现场客户/工厂问题与临时大活（带来源 `source`、收口方案 `resolution` 全局秒搜、一键复制为 Obsidian 复盘 Markdown）。
  - `project`：跨天项目（可勾选子任务、`⚡` 5 分钟待讨论外层高亮、严格 1 层 `parent_id` 关联子项，子项归档自动向父项目写同步日志）。
- **未闭环静置提醒**：可自定义 `issue` / `waiting_on` / `project` 静置天数阈值；只要设置了未来的 `due_at` 定时提醒，系统自动免打扰、不误报静置。
- **多条转发暂存池**：`POST /api/inbox/stage` 先攒多条聊天记录和链接，发 `/tally` 指令后再触发 AI 汇总或调用 `POST /api/inbox/commit` 合并生成待确认草稿。
- **主动推送与早报**：网页设置面板配置（存 `tally.db`，环境变量兜底），内置 60s 调度器支持 **Telegram / 企业微信 / 钉钉（含 HMAC 加签）/ 通用 Webhook**。
- **GitHub Release OTA 检测与更新**：支持自动检测最新 GitHub Release、页面顶部/推送渠道提醒、跳转 Release 页面，以及 Linux 下带 SHA-256 校验的一键 OTA 更新。
- **安全与零锁死备份**：支持独立 **TOTP 2FA**（本地离线生成 SVG 二维码，口令可选默认不开启）+ 90 天可撤销 Session Cookie + IP 防爆破限流；每日 `VACUUM INTO` 自动热备（保留 14 份）+ 一键导出 JSON / Markdown。
- **AI HTTP 硬护栏**：Bearer Token 严禁 `DELETE`、改列、改设置/安全/更新、覆盖手写核心字段及静默归档 `quick` 或无方案的 `issue`。

## 快速启动

```bash
go mod tidy
go test -v ./...
go run .
```

交叉编译为静态 Linux 单二进制（零 CGO，内嵌全部前端与 `tzdata`）：

```bash
make build-linux VERSION=v1.0.0
# 产物：dist/tally-linux-amd64
```

生产环境参考 [deploy/tally.service](deploy/tally.service) 配置 `systemd` 服务。后续推送 `v*` 标签（如 `git tag v1.0.1 && git push origin v1.0.1`）会自动通过 GitHub Actions 构建全平台二进制与 `checksums.txt` 并发布 GitHub Release，已部署实例即可收到 OTA 更新提醒。

## 环境变量

| 变量 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `TALLY_HOST` | `127.0.0.1` | 监听地址（反代场景保持 `127.0.0.1`） |
| `TALLY_PORT` | `8787` | 监听端口 |
| `TALLY_DB_PATH` | `./tally.db` | SQLite 数据文件路径 |
| `TALLY_TZ` | `Asia/Shanghai` | 时区（驱动到期提醒、早报、重复周期与热备日期） |
| `TALLY_BASE_URL` | 空 | 公网访问地址（用于推送通知直达链接） |
| `TALLY_AGENT_TOKEN` | 自动生成 | AI 秘书 Bearer Token（未设时首次启动写入 `.agent_token`） |
| `TALLY_HUMAN_TOKEN` | 空（关闭） | 可选人类访问口令；默认关闭，推荐直接用网页内的 TOTP 2FA |
| `TALLY_2FA_SECRET` | 空 | 可选固定 Base32 TOTP 密钥（设置后由环境变量托管） |
| `TALLY_TRUST_PROXY` | `false` | 位于 Cloudflare / Nginx 反代后建议设为 `true` |
| `TALLY_BACKUP_DIR` | `./backups` | SQLite 自动热备目录 |
| `TALLY_BACKUP_KEEP` | `14` | 热备快照保留份数 |
| `TALLY_UPDATE_REPO` | `jefine/tally` | OTA 检测指向的 GitHub 仓库（`owner/repo`） |
| `TALLY_GITHUB_TOKEN` | 空 | 可选 GitHub Token（避免共享 IP 触发 GitHub API 匿名限流） |
| `TALLY_TG_BOT_TOKEN` / `TALLY_TG_CHAT_ID` / `TALLY_TG_API_BASE` | 空 | Telegram 推送环境变量兜底 |
| `TALLY_WECOM_WEBHOOK` | 空 | 企业微信群机器人环境变量兜底 |
| `TALLY_DINGTALK_WEBHOOK` / `TALLY_DINGTALK_SECRET` | 空 | 钉钉机器人环境变量兜底 |
| `TALLY_WEBHOOK_URL` | 空 | 通用 Webhook 环境变量兜底 |

## 开源协议 / License

本项目采用 **[MIT + No Capture License (MITNC-1.1)](LICENSE)**（`SPDX-License-Identifier: LicenseRef-MITNC-1.1`），详见仓库根目录 [LICENSE](LICENSE)。
