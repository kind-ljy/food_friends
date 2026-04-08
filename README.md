# Food Friends 🍽️ 饭搭子

基于食物偏好匹配的美食社交平台，找到口味相投的饭搭子，一起约饭、打卡、分享。

## 功能特性

### 核心功能
- **约饭帖子** — 发布/浏览/报名/管理约饭帖，支持菜系筛选和状态筛选
- **智能匹配** — 基于口味偏好（菜系40%+辣度20%+预算20%+饮食禁忌20%）的匹配算法
- **今日推荐** — 综合口味匹配+信誉+活跃度的卡片式饭搭子推荐
- **即时聊天** — 帖子群聊 + 私信，支持消息预览

### 社交功能
- **动态 Feed** — 图文动态分享美食体验，支持点赞和评论
- **饭友关系** — 互相标记饭友，查看共同约饭次数
- **用户画像** — emoji 头像 + 性别/年龄段 + 12 种个人标签
- **用户主页** — 查看他人等级/评价/打卡/动态，可私信/加饭友

### 约饭闭环
- **评价系统** — 约饭后互评（准时/有趣/合拍 1-5 星）
- **美食打卡** — 餐厅打卡 + 评分 + 感受
- **等级系统** — 10 级（饭圈新人→美食之神），评价+10/打卡+20/约饭+30 EXP
- **约饭日历** — 月视图查看约饭安排

### 运营功能
- **帖子自动过期** — 定时器自动将过期帖子标记为 expired
- **未读红点** — 待处理报名 + 待评价提醒
- **今日约饭置顶** — 首页醒目展示今天的约饭
- **快捷发帖模板** — 一键填充常见约饭场景

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go + Gin + GORM + JWT |
| 数据库 | SQLite (开发) / PostgreSQL (生产) |
| 前端 Web | 纯 HTML/CSS/JS 单页应用 |
| 前端 Native | React Native + TypeScript (可选) |

## 快速开始

```bash
# 启动后端（默认 SQLite，无需安装数据库）
cd backend
CGO_ENABLED=1 SERVER_PORT=8888 go run cmd/server/main.go

# 启动前端（静态文件服务）
cd web
python3 -m http.server 3000 --bind 0.0.0.0

# 访问
# 电脑: http://localhost:3000
# 手机(同WiFi): http://<电脑IP>:3000
```

## API 概览 (55+ 端点)

```
认证:    POST /auth/register, /auth/login
用户:    GET|PUT /users/me, /users/me/preferences, /users/me/level
帖子:    CRUD /posts, /posts/:id/join, /posts/:id/participants/:uid
聊天:    GET|POST /conversations, /conversations/:id/messages
评价:    POST /reviews, GET /users/:id/reviews
打卡:    POST /checkins, GET /users/me/checkins
推荐:    GET /recommend/daily, PUT /recommend/:id
餐厅:    GET /restaurants/nearby, /restaurants/cuisine/:c
动态:    CRUD /feeds, /feeds/:id/like, /feeds/:id/comments
饭友:    GET /buddies, POST /buddies/:id
通知:    GET /badges, /posts/pending-reviews
```

## 项目结构

```
food_friends/
├── backend/              # Go 后端
│   ├── cmd/server/       # 入口
│   └── internal/
│       ├── model/        # 数据模型 (12个)
│       ├── repository/   # 数据访问层
│       ├── service/      # 业务逻辑层
│       ├── handler/      # HTTP Handler
│       ├── middleware/    # Auth + CORS
│       ├── router/       # 路由注册
│       └── pkg/          # JWT + Response
├── web/                  # Web 前端 (单页应用)
├── mobile/               # React Native (可选)
└── docs/plans/           # 设计文档
```

## License

MIT
