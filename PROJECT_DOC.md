# Vedio-Summan 项目文档

## 项目概述

视频 AI 总结与下载工具，支持从多个平台下载视频并使用 AI 生成摘要和章节。

**技术栈**:
- **后端**: Go (Gin 框架) + SQLite (GORM) + yt-dlp + ffmpeg
- **前端**: React + TypeScript + Vite + Tailwind CSS + Zustand
- **AI 服务**: OpenAI Whisper (语音转文字) + GPT-4o (生成摘要)
- **容器化**: Docker + Docker Compose + Nginx

---

## 项目结构

```
vedio-summan/
├── backend/              # Go 后端
│   ├── main.go          # 入口文件
│   ├── config/          # 配置
│   ├── internal/
│   │   ├── model/       # 数据模型
│   │   ├── repository/ # 数据访问层
│   │   ├── service/    # 业务逻辑
│   │   ├── handler/    # HTTP 处理器
│   │   └── middleware/ # 中间件
│   └── pkg/
│       ├── database/   # 数据库初始化
│       └── storage/    # 文件存储管理
├── front/               # React 前端
├── storage/            # 文件存储目录
├── cookies/           # Cookie 文件存储
└── docker-compose.yml # Docker 编排
```

---

## 前端结构 (front/src)

### 页面路由

| 页面 | 路由 | 功能 |
|------|------|------|
| HomePage | `/` | 首页，视频列表、统计、URL输入 |
| ProcessingPage | `/processing/:jobId` | 显示下载进度和状态 |
| SummaryPage | `/summary/:videoId` | 显示视频摘要 |
| CookiePage | `/cookies` | 管理各平台 Cookie |

### 核心组件

- `VideoUploader.tsx` - 本地文件上传，支持拖拽
- `UrlInput.tsx` - URL 输入和解析
- `Header.tsx` - 导航栏

### 状态管理 (Zustand)

文件: `front/src/stores/appStore.ts`

---

## 后端结构 (backend)

### API 端点 (`/api/v1/`)

| 方法 | 端点 | 功能 |
|------|------|------|
| GET | `/health` | 健康检查 |
| POST | `/videos/upload` | 上传本地视频 |
| POST | `/videos/url` | 提交视频 URL |
| GET | `/videos/info` | 获取视频信息 |
| GET | `/videos/:video_id` | 获取视频详情 |
| GET | `/videos/:video_id/download` | 下载视频 |
| DELETE | `/videos/:video_id` | 删除视频 |
| POST | `/videos/cookie` | 上传 Cookie |
| GET | `/cookies` | 列出 Cookies |
| DELETE | `/cookies/:platform` | 删除 Cookie |
| POST | `/cookies/validate` | 验证 Cookie |
| GET | `/jobs/:job_id` | 获取任务状态 |
| GET | `/jobs/:job_id/stream` | SSE 流式任务状态 |
| GET | `/summaries/:video_id` | 获取视频摘要 |
| GET | `/platforms` | 列出支持的平台 |

---

## 数据模型

### Video
- ID, Title, SourceType, SourceURL, FilePath
- Duration, Status, Quality, ThumbnailPath

### Job
- ID, VideoID, Status, Progress
- CurrentStep, ErrorMessage

### Summary
- VideoID, OverallSummary, FullTextTranscript
- ModelUsed

### Chapter
- VideoID, Title, StartTime, EndTime
- Summary, KeyPoints (JSON)

### Platform
- Name, DisplayName, URLPatterns
- Region, Priority, CookiePath

---

## 支持的平台

**国际平台**: YouTube, Twitter, Pornhub, TikTok, Instagram, Facebook, Reddit, Twitch, Vimeo

**国内平台**: 微博, Bilibili, 抖音, 快手, 小红书, 知乎, 斗鱼, 虎牙, 爱奇艺, 腾讯视频, 优酷

**质量选项**: best, 1080p, 720p, 480p, 360p, audio

---

## 配置

文件: `backend/config/config.go`

```go
DatabaseURL  = "vedio_summan.db"
StoragePath  = "./storage"
CORSOrigins  = "http://localhost:3000,http://localhost:5173"
MaxFileSize  = 2GB
WhisperModel = "whisper-1"
```

**环境变量**:
- `OPENAI_API_KEY` - OpenAI API 密钥
- `STORAGE_PATH` - 存储路径
- `DATABASE_URL` - 数据库路径

---

## Cookie 管理

**存储位置**: `cookies/{platform}_cookies.txt`

**支持的格式**:
- Netscape 格式
- JSON (从 Cookie Editor 导出)

**转换函数**: `convertCookieJSONToNetscape()`

---

## 关键文件路径

| 文件 | 路径 |
|------|------|
| 后端入口 | `backend/main.go` |
| 配置 | `backend/config/config.go` |
| 数据库 | `backend/pkg/database/database.go` |
| 存储 | `backend/pkg/storage/storage.go` |
| 视频 Handler | `backend/internal/handler/video_handler.go` |
| 下载服务 | `backend/internal/service/download_service.go` |
| 处理服务 | `backend/internal/service/process_service.go` |
| 前端入口 | `front/src/App.tsx` |
| 状态管理 | `front/src/stores/appStore.ts` |
| API 客户端 | `front/src/api/client.ts` |
| Cookie 页面 | `front/src/pages/CookiePage.tsx` |

---

## 视频处理流程

1. **上传/URL提交** → 创建 Video + Job 记录
2. **下载** (URL 源) → 使用 yt-dlp 下载
3. **Cookie 处理** → 优先使用浏览器 Cookie，其次使用文件 Cookie
4. **转录** → 使用 Whisper 生成文字稿
5. **AI 摘要** → 使用 GPT-4o 生成章节和摘要
6. **完成** → 标记 Video 状态为 completed

---

## 文件存储结构

```
storage/
├── uploads/{videoID}/      # 上传的视频文件
├── processed/{videoID}/    # 处理后的文件
├── thumbnails/             # 视频缩略图
└── cookies/                # Cookie 文件
```
