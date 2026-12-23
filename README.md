# EMT Forum

可以在线写学习笔记、记录游戏体验的中文 Markdown 论坛。首页保留海边车站原画的留白，夜间可以切换到灯火里的站台。长文使用独立的阅读配色，目录和评论放在正文两侧。

![日间首页，海边车站与论坛文章列表](docs/screens/home.png)

## 在本机运行

安装带 Compose v2.20.2 以上版本的 Docker、Git 和 OpenSSL。在 macOS、Linux 或 Windows 的 WSL 终端运行以下命令。

```sh
git clone https://github.com/emt11/emt-forum.git
cd emt-forum
./scripts/up.sh
```

打开 [论坛首页](http://127.0.0.1:3188)，也可以直接进入 [试写示例](http://127.0.0.1:3188/editor?template=ue5) 和 [游戏手记](http://127.0.0.1:3188/post/1)。第一次启动会构建镜像、生成本地 `.env`、执行数据库迁移，并写入一组示例文章、评论和互动数据。示例作者无法登录。想从空论坛开始，可在第一次启动前运行 `./scripts/up.sh --init`，再把 `.env` 的 `SEED_DEMO` 改为 `false`。

点击右上角头像注册，妥善保存只显示一次的恢复码。管理员由站点维护者指定。将下面的 `your_name` 换成已注册的用户名，运行后刷新页面即可看到「管理论坛」。

```sh
docker compose exec api /app/server promote your_name
```

默认仅开放本机访问。停止服务使用 `docker compose stop`，重新运行 `./scripts/up.sh` 会保留数据。域名、HTTPS、备份、开发与测试见 [运行手册](docs/operations.md)。

## 可以做什么

| 场景 | 操作 |
| --- | --- |
| 写笔记 | Markdown 实时预览、拖动分屏、同步滚动、快捷键、公式、代码高亮、Mermaid 图表、历史版本 |
| 图文迁移 | 粘贴或拖入图片，导入单篇 MD 配图或 ZIP，补齐缺图，下载纯 Markdown 或带原图的 ZIP |
| 游戏手记 | 添加游戏名、评分和标签，把结局放入可展开的剧透段落 |
| 发布与分享 | 草稿自动保存，支持私密、指定读者和公开发布。已发布文章的修改需确认更新 |
| 笔记整理 | 三级分类、标签建议、按分类和标签组合筛选，个人文件夹仅作者可见 |
| 阅读 | 可调宽度的折叠目录、字号、纸张颜色、专注阅读、侧栏讨论，手机可在底部导航切换版块 |
| 社区 | 分区、搜索、筛选、关注、点赞、收藏分组、回复、提及、通知、浏览历史、屏蔽和举报 |
| 背景 | 日间、夜间和跟随系统，内置原画与光影动效，上传静态图片、GIF 或视频，可暂停并调整亮度和模糊 |
| 管理 | 处理举报、管理分区和用户、置顶、加精和删除文章 |

### 整理和阅读笔记

- 在「发布文章」或「更新文章」里逐级填写分类，例如「计算机图形学 → GAMES101 → 光栅化」。最多三级，每级限 40 字，可以只填前一两级。清空上级会同时清空下级。分类跟随文章的可见范围，个人文件夹仍然仅自己可见。
- 输入标签后按回车或逗号，支持 `游戏 AI` 这样带空格的名称。每篇最多 10 个标签，每个限 30 字。点击文章上的标签或在搜索框输入 `#光栅化` 可以查找同标签的文章。
- 在分区、文库或搜索页打开「分类与标签」。点箭头展开或折叠，点分类名查看该分类及下级的全部笔记，再点标签缩小范围。选择分类后从分区页发帖，可以沿用当前分类和标签。
- 阅读时拖动目录右侧的分隔线调整宽度，双击恢复默认的 276 像素。也可用 Tab 聚焦分隔线，按左右键微调，按回车重置。宽度随阅读偏好保存，窄屏自动为正文留出空间。
- 文章目录按 Markdown 标题层级生成。点箭头只折叠该节，点标题跳到正文，目录右上角可以全部折叠或展开。手机上点阅读页顶部的目录按钮。

已有站点更新时，Go API 启动后会自动添加分类字段。此前的文章保持未分类，原有的标签和个人文件夹会保留。

### 带图文档

例如在 `游记.md` 中写 `![沿海列车](images/train.webp)`。选择「导入 MD」时可以一起选中正文与图片，也可以把下面的目录整体压缩为 ZIP。下载时选择「MD + 图片（ZIP）」，解压后相对路径仍然有效。

```text
游记/
├── 游记.md
└── images/
    └── train.webp
```

- 每次导入一篇 UTF-8 编码的 `.md` 或 `.markdown`，正文上限 2 MiB，最多 100 张图片。支持 JPG、PNG、WebP、GIF，单张至多 12 MiB，图文展开后合计至多 80 MiB。
- 图片放在正文同级目录或子目录中。若多个目录有同名图片，使用 ZIP 可保留完整路径。外部图片链接保持原样，打包时只包含文档附件。
- 访客可试写并在浏览器中保存，登录后可上传附件和同步草稿。按 `Ctrl / ⌘ + S` 保存。两处同时编辑遇到版本冲突时，可以先下载本机副本再选择要保留的版本。
- 在「背景设置」中可以上传不超过 64 MiB 的 MP4、WebM，或不超过 12 MiB 的 GIF。后台处理为最长 60 秒的无声循环视频。系统开启减少动态效果时默认暂停播放。

## 页面实拍

截图来自运行中的站点。示例内容的时间、统计和登录后的个人信息会随使用情况变化。

| 夜间首页 | 背景设置 |
| --- | --- |
| ![夜间首页](docs/screens/night.png) | ![放学以后的教室](docs/screens/scene.png) |
| **暖纸阅读** | **夜间阅读** |
| ![暖纸阅读](docs/screens/read.png) | ![夜间阅读](docs/screens/dark.png) |

![Markdown 编辑器及图文分屏预览](docs/screens/editor.png)

| 手机首页 | 紧凑列表 | 文章阅读 | 移动编辑 |
| --- | --- | --- | --- |
| ![首页](docs/screens/mobile.png) | ![列表](docs/screens/list.png) | ![阅读](docs/screens/mobread.png) | ![编辑](docs/screens/mobedit.png) |

## 项目结构

- [frontend](frontend) 使用 Nuxt 4、Vue 3、TypeScript、Pinia、Tailwind CSS 和 Reka UI。编辑器基于 CodeMirror 6，正文由 markdown-it、KaTeX、Shiki 与 Mermaid 渲染。
- [backend](backend) 使用 Go、Gin、GORM、Goose、PostgreSQL、Redis 和 Asynq。独立 Worker 通过 libvips 与 FFmpeg 生成预览和背景视频。默认文件存储使用 Docker 数据卷，也可配置私有 S3 兼容存储。
- [docs/openapi.yaml](docs/openapi.yaml) 定义服务接口。前端类型从该文件生成。本地可访问 [OpenAPI 文件](http://127.0.0.1:3188/api/openapi.yaml) 和 [健康检查](http://127.0.0.1:3188/api/health)。
- [frontend/public/art](frontend/public/art) 保留日间站台、夜间站台、黄昏教室、电车和小猫等 PNG 原图。页面加载对应的 WebP 版本。[字体许可](frontend/public/licenses) 随站点提供。
- [compose.yaml](compose.yaml) 编排前后端、后台任务、数据库、缓存和 Caddy 网关。开发环境与浏览器测试使用独立的数据库和文件目录。
