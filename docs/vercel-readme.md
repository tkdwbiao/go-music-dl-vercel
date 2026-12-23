## 本仓库的 Vercel 部署版

这个分支保存最近一次通过生产健康检查的应用源码。GitHub Actions 拉取上游源码，应用 `main` 分支 `overlay/` 中的适配，完成测试和 Vercel 部署后更新这里。[vercel-release.txt](vercel-release.txt) 第一行是上游提交，第二行是适配目录的 Git 标识。部署记录可在仓库的 **Actions** 中查看。[上游 Go Music DL](https://github.com/guohuiyuan/go-music-dl)

### 登录和存储

- 搜索、试听和管理设置通过部署域名下的 `/music/login` 登录。管理员由 Vercel 在实例启动时配置，打开 `/music/setup` 会跳转到登录页。
- 登录凭据来自 Vercel 的生产环境变量 `MUSIC_DL_ADMIN_USERNAME`、`MUSIC_DL_SITE_PASSWORD` 和 `MUSIC_DL_ADMIN_SESSION_SECRET`。同一浏览器的登录会话有效期为 7 天。首次换到自定义域名时，需要在该域名登录一次。
- 音乐平台 Cookie、自建歌单、运行设置和服务器下载文件保存在实例的临时目录，实例回收后可能丢失。

以下为上游使用文档。安装桌面版、使用 CLI/TUI 或自己用 Docker 运行时，可参照对应章节。
