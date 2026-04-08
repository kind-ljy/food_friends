# 饭搭子 App（Food Friends）设计文档

> 日期: 2026-04-08
> 状态: 待评审

## 1. 产品定位

**一句话描述**: 基于食物偏好匹配的社交约饭平台，让你找到口味相投的饭搭子。

**核心价值**: 解决"一个人不知道吃什么、找不到人一起吃饭"的痛点。

**目标用户**: 上班族、大学生、新到一个城市的人。

## 2. 技术栈

| 层级 | 技术选型 | 说明 |
|------|---------|------|
| 后端 | Go + Gin/Echo | 高性能 REST API |
| 数据库 | PostgreSQL | 主数据库，支持地理位置查询(PostGIS) |
| 缓存 | Redis | 会话管理、匹配缓存、实时消息队列 |
| 即时通讯 | WebSocket (gorilla/websocket) | 聊天功能 |
| 移动端 | React Native + TypeScript | 跨平台(iOS/Android) |
| 地图 | 高德地图 SDK | 定位 + 附近餐厅 |
| 对象存储 | MinIO / 云存储 | 用户头像、帖子图片 |
| 认证 | JWT | 用户名密码登录，预留第三方登录扩展 |

## 3. 分阶段交付方案

### 方案推荐：三阶段渐进交付 ✅

全部功能拆成 3 个阶段，每阶段都是可独立运行的完整产品：

---

### Phase 1: 核心闭环（约 2-3 周）
> 目标：用户能注册、设置偏好、发帖约饭、浏览和响应帖子

**功能清单：**
1. **用户系统**
   - 注册/登录（用户名 + 密码）
   - 个人资料（昵称、头像、简介）
   - 口味偏好设置（喜欢的菜系、辣度、饮食习惯等）

2. **约饭帖子**
   - 发布约饭帖（标题、描述、菜系、时间、地点、人数上限）
   - 帖子列表（按时间/距离排序）
   - 帖子详情 + 报名参加
   - 我发布的 / 我参加的帖子

3. **基础匹配**
   - 根据口味偏好计算匹配度分数
   - 帖子列表按匹配度排序选项

**数据模型核心：**
```
User: id, username, password_hash, nickname, avatar, bio, created_at
FoodPreference: id, user_id, cuisine_types[], spicy_level, dietary[], budget_range
Post: id, author_id, title, description, cuisine_type, location, lat, lng,
      dining_time, max_people, status(open/full/closed), created_at
PostParticipant: id, post_id, user_id, status(pending/accepted/rejected), joined_at
```

---

### Phase 2: 社交增强（约 2 周）
> 目标：匹配成功后能聊天，约饭后能互评

**功能清单：**
4. **即时聊天**
   - 帖子内群聊（参与者之间）
   - 私信（一对一聊天）
   - 消息通知（新消息、报名通知）

5. **评价系统**
   - 约饭结束后互评（准时、有趣、合拍度 1-5 星）
   - 用户信誉分展示
   - 历史约饭记录

**数据模型增量：**
```
Conversation: id, type(group/private), post_id, created_at
Message: id, conversation_id, sender_id, content, type(text/image), created_at
Review: id, post_id, reviewer_id, reviewee_id, punctuality, personality,
        compatibility, comment, created_at
```

---

### Phase 3: 智能推荐（约 2 周）
> 目标：智能匹配推荐 + 附近餐厅

**功能清单：**
6. **智能匹配推荐**
   - 基于偏好 + 历史评价 + 地理位置的综合推荐算法
   - "今日推荐饭搭子"（类似探探的卡片式匹配）
   - 匹配成功后可发起约饭

7. **附近餐厅**
   - 地图显示附近餐厅
   - 按菜系/距离/评分筛选
   - 帖子关联餐厅

---

## 4. 系统架构

```
┌─────────────────────────────────────────────┐
│              React Native App               │
│  (用户端 - iOS/Android)                      │
└──────────────┬──────────────────────────────┘
               │ HTTPS / WebSocket
               ▼
┌─────────────────────────────────────────────┐
│            Go API Server (Gin)              │
│  ┌──────────┬──────────┬──────────────────┐ │
│  │ Auth     │ Post     │ Chat (WebSocket) │ │
│  │ Module   │ Module   │ Module           │ │
│  ├──────────┼──────────┼──────────────────┤ │
│  │ User     │ Match    │ Review           │ │
│  │ Module   │ Engine   │ Module           │ │
│  └──────────┴──────────┴──────────────────┘ │
└──────┬──────────┬───────────┬───────────────┘
       │          │           │
       ▼          ▼           ▼
  PostgreSQL    Redis      Object Storage
  (PostGIS)   (Cache+MQ)   (头像/图片)
```

## 5. API 设计概要 (Phase 1)

```
POST   /api/v1/auth/register        注册
POST   /api/v1/auth/login           登录

GET    /api/v1/users/me             获取当前用户信息
PUT    /api/v1/users/me             更新个人资料
PUT    /api/v1/users/me/preferences 更新口味偏好
GET    /api/v1/users/:id            查看他人资料

POST   /api/v1/posts                发布约饭帖
GET    /api/v1/posts                帖子列表（支持筛选/排序）
GET    /api/v1/posts/:id            帖子详情
PUT    /api/v1/posts/:id            更新帖子
DELETE /api/v1/posts/:id            删除帖子
POST   /api/v1/posts/:id/join      报名参加
PUT    /api/v1/posts/:id/participants/:uid  处理报名(接受/拒绝)

GET    /api/v1/posts/mine           我发布的帖子
GET    /api/v1/posts/joined         我参加的帖子
```

## 6. 匹配算法设计

**Phase 1 - 基础匹配分数：**

```
match_score = w1 * cuisine_overlap    // 菜系重合度 (权重 0.4)
            + w2 * spicy_compatibility // 辣度相似度 (权重 0.2)
            + w3 * budget_overlap      // 预算匹配度 (权重 0.2)
            + w4 * dietary_compatible  // 饮食禁忌兼容 (权重 0.2)
```

**Phase 3 - 增强匹配：**
- 加入历史评价数据（合拍度高的用户优先推荐）
- 加入地理位置权重（距离越近分数越高）
- 加入活跃度因子（活跃用户优先展示）

## 7. 项目目录结构

```
food_friends/
├── backend/                    # Go 后端
│   ├── cmd/
│   │   └── server/
│   │       └── main.go         # 入口
│   ├── internal/
│   │   ├── config/             # 配置
│   │   ├── handler/            # HTTP Handler
│   │   ├── middleware/         # 中间件(Auth, CORS, Logger)
│   │   ├── model/              # 数据模型
│   │   ├── repository/         # 数据访问层
│   │   ├── service/            # 业务逻辑层
│   │   └── pkg/                # 内部公共工具
│   ├── migrations/             # 数据库迁移
│   ├── go.mod
│   └── go.sum
├── mobile/                     # React Native 前端
│   ├── src/
│   │   ├── api/                # API 调用
│   │   ├── components/         # 通用组件
│   │   ├── screens/            # 页面
│   │   ├── navigation/         # 路由导航
│   │   ├── store/              # 状态管理
│   │   ├── hooks/              # 自定义 Hooks
│   │   ├── types/              # TypeScript 类型
│   │   └── utils/              # 工具函数
│   ├── package.json
│   └── tsconfig.json
├── docs/
│   └── plans/
└── README.md
```

## 8. 特色功能建议（额外想法）

以下是一些可以让你的 App 更有差异化的功能，供后续考虑：

1. **AA 制分账** - 约饭结束后一键分账，集成支付
2. **美食地图打卡** - 和饭搭子一起打卡的餐厅地图
3. **口味雷达图** - 可视化展示个人口味偏好
4. **约饭日历** - 日历视图查看约饭安排
5. **美食挑战** - 发起美食挑战活动（如"一周吃遍 XX 美食街"）
6. **饭搭子等级** - 约饭次数越多等级越高，解锁更多功能

## 9. 决策记录

- [x] 技术栈: Go 后端 + React Native 移动端
- [x] 登录方式: 用户名密码（预留第三方登录）
- [x] 交付方式: 三阶段渐进交付
- [x] Phase 1 设计已确认 (2026-04-08)
- [x] 匹配算法权重已确认：菜系40%、辣度20%、预算20%、饮食禁忌20%
- [x] 优先额外功能：美食打卡地图、口味雷达图、约饭日历、饭搭子等级系统（归入 Phase 2/3）
