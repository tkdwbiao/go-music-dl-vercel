## 本仓库的 Vercel 部署版

这个分支保存最近一次通过生产健康检查的应用源码。GitHub Actions 拉取上游源码，应用 `main` 分支 `overlay/` 中的适配，完成测试和 Vercel 部署后更新这里。[vercel-release.txt](vercel-release.txt) 第一行是上游提交，第二行是适配目录的 Git 标识。部署记录可在仓库的 **Actions** 中查看。[上游 Go Music DL](https://github.com/guohuiyuan/go-music-dl)

### 登录和存储

- 搜索、试听和管理设置通过部署域名下的 `/music/login` 登录。管理员从 PostgreSQL 读取，数据库保存密码哈希。管理员初始化完成后，访问 `/music/setup` 会跳到登录页。
- 运行设置、自建歌单和音乐平台 Cookie 在 PostgreSQL 中跨实例保留。音乐平台 Cookie 在写入数据库前由 `MUSIC_DL_COOKIE_ENCRYPTION_KEY` 对应的密钥加密。
- 同一浏览器的登录会话有效期为 7 天。第一次使用自定义域名需要在该域名登录。下载文件、本地文件索引和下载队列使用实例的临时存储。

以下为上游使用文档。安装桌面版、使用 CLI/TUI 或自己用 Docker 运行时，可参照对应章节。
