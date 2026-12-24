# Go Music DL 的 Vercel 部署

这个仓库把上游 Go Music DL 的 Web 版定期同步到 Vercel。网页入口是部署域名下的 `/music`，管理员登录页位于 `/music/login`。桌面版安装和原项目使用说明见 [上游仓库](https://github.com/guohuiyuan/go-music-dl)。

## 两个分支怎么用

| 分支 | 内容 | 修改入口 |
| --- | --- | --- |
| `main` | 工作流、Vercel 适配文件和部署说明 | 改工作流请编辑 [sync-vercel.yml](.github/workflows/sync-vercel.yml)。要让应用改动随上游更新保留，请更新 [overlay/](overlay/)。 |
| `vercel` | 最近一次部署并通过健康检查的完整应用源码 | 在这里查阅上线代码。自动同步会重新生成这个分支。`vercel-release.txt` 第一行记录上游提交，第二行记录适配目录的 Git 标识。 |

[overlay/main.go](overlay/main.go) 负责启动适用于 Vercel 的 Web 服务，[overlay/vercel.json](overlay/vercel.json) 选择 Go 运行环境，[overlay/web.patch](overlay/web.patch) 将后端适配应用到上游代码。手机与桌面布局由 [overlay/frontend/](overlay/frontend/) 维护。`vercel` 分支 README 的部署说明由 [docs/vercel-readme.md](docs/vercel-readme.md) 维护。

## 自动更新怎么跑

1. GitHub Actions 每 6 小时检查一次上游 `main`。上游提交和 `overlay/` 都没变时，跳过构建和部署。
2. 有变更时，从指定上游提交生成源码，应用 Vercel 适配，运行 Web 测试、编译和跨实例 PostgreSQL 验证。
3. 测试通过后，向现有 Vercel 项目发布生产版本。Vercel 构建成功后将正式域名切到该版本。
4. 正式站的 `/music/healthz` 验证通过后，工作流把这份源码和版本记录推到 `vercel` 分支。

要立即检查更新，请进入仓库的 **Actions → Sync Go Music DL to Vercel → Run workflow**，选择 `main` 后运行。适配冲突或测试失败时，先看 `validate` 日志。部署失败时，看 `deploy` 日志和 Vercel 的 **Deployments** 页面。如果失败发生在健康检查或推送 `vercel` 分支的阶段，先看 Vercel 当前生产版本，因为域名可能已经切换。

## 域名与凭据

- 自定义域名可通过 Cloudflare 的 **CNAME（仅 DNS）** 指向 Vercel。使用同一个 Vercel 项目继续部署，访问地址和管理员凭据会沿用当前配置。
- GitHub Actions 用仓库密钥 `VERCEL_TOKEN` 部署。令牌到期或撤销时，在仓库的 **Settings → Secrets and variables → Actions** 更新后手动运行一次。
- 工作流使用 GitHub 仓库所有者作为 Vercel 团队标识，并从 Vercel 查询项目的生产域名进行健康检查。
- Vercel 生产环境通过 `DATABASE_URL` 连接 PostgreSQL，应用设置、音乐平台 Cookie、自建歌单和管理员凭据保存在数据库。`MUSIC_DL_COOKIE_ENCRYPTION_KEY` 用于加密存入数据库的音乐平台 Cookie。
- 首次启动空数据库时，可以用 `MUSIC_DL_ADMIN_USERNAME`、`MUSIC_DL_SITE_PASSWORD` 和 `MUSIC_DL_ADMIN_SESSION_SECRET` 初始化单个管理员。确认管理员已经写入数据库后可移除这三个变量。下载文件、本地文件索引和下载队列仍随实例回收。

部署源码沿用 [上游 AGPL-3.0 许可证](LICENSE)。
