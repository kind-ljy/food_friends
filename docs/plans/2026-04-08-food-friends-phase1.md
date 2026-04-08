# Food Friends — Phase 1 实施计划

> 设计文档: [food-friends-design.md](./2026-04-08-food-friends-design.md)
> 目标: 跑通"注册 → 设置偏好 → 发帖约饭 → 浏览报名"核心闭环
> 方法: TDD 驱动，每个 Task 先写测试再实现

---

## Task 1: 后端项目脚手架

**目标**: 搭建 Go 后端项目骨架，能启动并返回健康检查。

**步骤**:
1. 初始化 Go module (`go mod init github.com/food-friends/backend`)
2. 引入 Gin 框架
3. 创建目录结构: `cmd/server/`, `internal/{config,handler,middleware,model,repository,service,pkg}`
4. 实现 `GET /health` 返回 `{"status":"ok"}`
5. 编写配置加载（支持环境变量 + config.yaml）
6. 编写 `main.go` 启动入口

**测试**: 健康检查接口测试
**完成标志**: `go test ./...` 通过，`go run cmd/server/main.go` 能启动并响应 `/health`

---

## Task 2: 数据库连接 + 迁移框架

**目标**: 连接 PostgreSQL，建立迁移机制。

**步骤**:
1. 引入 `gorm` + PostgreSQL driver
2. 编写数据库连接配置和初始化
3. 引入 `golang-migrate` 迁移工具
4. 创建首个迁移：`users` 表
5. 编写数据库连接健康检查

**测试**: 数据库连接测试（可用 SQLite 做单测替代）
**完成标志**: 迁移能执行，users 表创建成功

---

## Task 3: 用户注册接口

**目标**: 实现用户注册 API。

**步骤**:
1. 定义 User model（id, username, password_hash, nickname, avatar, bio, created_at, updated_at）
2. 实现 UserRepository（Create, GetByUsername）
3. 实现 UserService（Register: 校验 + 密码哈希 + 创建）
4. 实现 `POST /api/v1/auth/register` handler
5. 参数校验：用户名长度、密码强度、用户名唯一性

**测试**:
- Repository 层: 创建用户、用户名重复检测
- Service 层: 注册成功、用户名已存在、密码太短
- Handler 层: HTTP 请求/响应测试

**完成标志**: 注册接口能正常创建用户，重复用户名返回错误

---

## Task 4: 用户登录 + JWT 认证

**目标**: 实现登录和 JWT token 认证中间件。

**步骤**:
1. 实现 `POST /api/v1/auth/login`（验证密码，签发 JWT）
2. 实现 JWT 中间件（解析 token，注入 user_id 到 context）
3. 实现 `GET /api/v1/users/me`（获取当前用户信息）
4. Token 过期时间配置化

**测试**:
- 登录成功返回 token
- 错误密码返回 401
- 无 token 访问受保护接口返回 401
- 过期 token 返回 401
- 有效 token 能获取用户信息

**完成标志**: 登录获取 token，带 token 能访问受保护接口

---

## Task 5: 用户资料更新

**目标**: 实现个人资料查看和更新。

**步骤**:
1. 实现 `PUT /api/v1/users/me`（更新昵称、头像URL、简介）
2. 实现 `GET /api/v1/users/:id`（查看他人资料，脱敏）
3. 参数校验：昵称长度、简介长度

**测试**:
- 更新昵称成功
- 查看自己资料返回完整信息
- 查看他人资料不返回敏感字段

**完成标志**: 用户可以更新和查看资料

---

## Task 6: 口味偏好设置

**目标**: 实现用户口味偏好的 CRUD。

**步骤**:
1. 定义 FoodPreference model（id, user_id, cuisine_types[], spicy_level, dietary_restrictions[], budget_min, budget_max）
2. 定义菜系枚举（川菜、粤菜、湘菜、日料、韩料、西餐、火锅、烧烤、东南亚、素食...）
3. 定义辣度等级（不吃辣、微辣、中辣、重辣、变态辣）
4. 定义饮食限制（无、素食、清真、无麸质、低碳水...）
5. 实现 `PUT /api/v1/users/me/preferences`（创建或更新偏好）
6. 实现 `GET /api/v1/users/me/preferences`（获取偏好）

**测试**:
- 首次设置偏好（创建）
- 再次设置偏好（更新）
- 获取偏好返回正确数据
- 无效菜系/辣度值校验

**完成标志**: 用户可以设置和查看口味偏好

---

## Task 7: 发布约饭帖子

**目标**: 实现约饭帖子的发布。

**步骤**:
1. 定义 Post model（id, author_id, title, description, cuisine_type, location_name, latitude, longitude, dining_time, max_people, current_people, status, created_at, updated_at）
2. 定义帖子状态枚举（open/full/closed/expired）
3. 实现 PostRepository（Create, GetByID, Update, Delete, List）
4. 实现 PostService（CreatePost: 校验 + 创建，作者自动成为参与者）
5. 实现 `POST /api/v1/posts` handler

**测试**:
- 创建帖子成功
- 缺少必填字段返回错误
- 用餐时间不能是过去
- 人数上限校验（1-20）

**完成标志**: 能成功发布约饭帖子

---

## Task 8: 帖子列表和详情

**目标**: 实现帖子的浏览功能。

**步骤**:
1. 实现 `GET /api/v1/posts`（分页列表，支持筛选和排序）
   - 筛选: cuisine_type, status, dining_time 范围
   - 排序: 时间(默认)、距离、匹配度
   - 分页: page + page_size
2. 实现 `GET /api/v1/posts/:id`（详情，含作者信息和参与者列表）
3. 实现 `GET /api/v1/posts/mine`（我发布的帖子）
4. 实现 `GET /api/v1/posts/joined`（我参加的帖子）

**测试**:
- 列表分页正确
- 按菜系筛选
- 帖子详情包含参与者
- "我的帖子"只返回自己的

**完成标志**: 帖子可以被浏览、筛选、分页

---

## Task 9: 帖子更新和删除

**目标**: 实现帖子的修改和删除。

**步骤**:
1. 实现 `PUT /api/v1/posts/:id`（仅作者可修改）
2. 实现 `DELETE /api/v1/posts/:id`（仅作者可删除，软删除）
3. 权限校验：非作者操作返回 403

**测试**:
- 作者更新帖子成功
- 非作者更新返回 403
- 删除帖子后列表不再显示
- 非作者删除返回 403

**完成标志**: 帖子 CRUD 完整闭环

---

## Task 10: 报名参加约饭

**目标**: 实现报名参加和管理参与者。

**步骤**:
1. 定义 PostParticipant model（id, post_id, user_id, status, joined_at）
2. 定义参与状态枚举（pending/accepted/rejected）
3. 实现 `POST /api/v1/posts/:id/join`（报名参加）
4. 实现 `PUT /api/v1/posts/:id/participants/:uid`（作者接受/拒绝报名）
5. 接受报名时更新 current_people，满员自动更新状态为 full

**测试**:
- 报名成功，状态为 pending
- 重复报名返回错误
- 自己的帖子不能报名（已是参与者）
- 满员帖子不能报名
- 作者接受报名，current_people +1
- 作者拒绝报名
- 非作者无法处理报名

**完成标志**: 约饭报名和管理流程完整

---

## Task 11: 基础匹配分数计算

**目标**: 实现基于口味偏好的匹配分数。

**步骤**:
1. 实现匹配引擎 MatchEngine
2. 菜系重合度计算（交集/并集，权重 0.4）
3. 辣度相似度计算（|a-b|/max，权重 0.2）
4. 预算重叠度计算（区间重叠比，权重 0.2）
5. 饮食禁忌兼容度（无冲突 1.0，有冲突 0.0，权重 0.2）
6. 帖子列表接口增加 `sort=match` 排序选项
7. 帖子详情增加 match_score 字段

**测试**:
- 完全相同偏好 → 分数接近 1.0
- 完全不同偏好 → 分数接近 0.0
- 部分重叠 → 分数在 0.3-0.7
- 饮食禁忌冲突（如素食者 vs 烧烤帖）→ 兼容度为 0
- 无偏好设置时使用默认分数

**完成标志**: 帖子列表可按匹配度排序

---

## Task 12: React Native 项目脚手架

**目标**: 搭建移动端项目骨架。

**步骤**:
1. 初始化 React Native + TypeScript 项目
2. 安装核心依赖：React Navigation、Axios、AsyncStorage
3. 搭建导航结构（Auth Stack + Main Tab）
4. 配置 API 客户端（baseURL、拦截器、token 注入）
5. 创建目录结构: `src/{api,components,screens,navigation,store,hooks,types,utils}`

**测试**: 项目能启动，导航切换正常
**完成标志**: App 能启动，展示空白首页和登录页

---

## Task 13: 登录注册页面

**目标**: 实现移动端登录和注册界面。

**步骤**:
1. 实现登录页（用户名 + 密码 + 登录按钮）
2. 实现注册页（用户名 + 密码 + 确认密码 + 注册按钮）
3. 表单校验（前端校验）
4. 调用后端 API，存储 JWT token
5. 登录状态持久化（AsyncStorage）
6. 登录后跳转主页

**测试**: 注册 → 登录 → 进入主页流程通畅
**完成标志**: 用户可以在 App 上注册和登录

---

## Task 14: 个人资料和偏好设置页面

**目标**: 实现个人资料编辑和口味偏好设置。

**步骤**:
1. "我的"Tab 页：展示个人资料
2. 编辑资料页：修改昵称、简介
3. 口味偏好设置页：
   - 菜系多选（带图标的标签选择器）
   - 辣度滑块
   - 饮食限制多选
   - 预算范围（双滑块）
4. **口味雷达图**：用雷达图可视化展示偏好分布
5. 调用后端 API 保存

**测试**: 设置偏好保存后重新打开能回显
**完成标志**: 用户可以设置偏好并看到口味雷达图

---

## Task 15: 约饭帖子发布页面

**目标**: 实现移动端发布约饭帖。

**步骤**:
1. 发布帖子页面表单：
   - 标题输入
   - 描述输入
   - 菜系选择（下拉/标签）
   - 用餐时间选择器
   - 地点输入（文字输入，Phase 3 再加地图选点）
   - 人数选择
2. 表单校验
3. 调用后端 API 发布
4. 发布成功后跳转帖子详情

**测试**: 填写表单 → 发布 → 跳转详情
**完成标志**: 用户可以在 App 上发布约饭帖

---

## Task 16: 帖子列表和详情页面

**目标**: 实现约饭帖子的浏览体验。

**步骤**:
1. 首页 Tab：约饭帖子列表
   - 卡片式展示（标题、菜系标签、时间、地点、人数、匹配度百分比）
   - 下拉刷新 + 上拉加载更多
   - 筛选栏（菜系、排序方式）
2. 帖子详情页：
   - 完整信息展示
   - 作者信息（头像、昵称、口味匹配度）
   - 参与者列表
   - "我要参加"按钮
   - 作者视角：管理报名（接受/拒绝）
3. "我的帖子"和"我参加的"页面

**测试**: 浏览列表 → 点击详情 → 报名参加流程通畅
**完成标志**: 帖子浏览和报名的完整移动端体验

---

## Task 17: 端到端集成测试

**目标**: 验证完整的核心闭环。

**步骤**:
1. 后端集成测试：注册 → 登录 → 设偏好 → 发帖 → 别人浏览 → 报名 → 处理报名
2. 前后端联调确认
3. 修复集成过程中发现的问题
4. 编写 README：项目介绍、启动方式、API 文档链接

**测试**: 两个用户完成一次完整的约饭流程
**完成标志**: Phase 1 核心闭环跑通

---

## 执行顺序总览

```
后端基础 (Task 1-6)    →  帖子功能 (Task 7-11)  →  前端 (Task 12-16)  →  集成 (Task 17)
  ├─ T1: 项目脚手架        ├─ T7: 发布帖子          ├─ T12: RN 脚手架       └─ T17: 端到端测试
  ├─ T2: 数据库+迁移       ├─ T8: 列表和详情        ├─ T13: 登录注册页
  ├─ T3: 用户注册          ├─ T9: 更新和删除        ├─ T14: 资料+偏好页
  ├─ T4: 登录+JWT          ├─ T10: 报名参加         ├─ T15: 发布帖子页
  ├─ T5: 资料更新          └─ T11: 匹配分数         └─ T16: 列表详情页
  └─ T6: 口味偏好
```

---

## 执行模式

- **每个 Task 严格 TDD**: 先写失败测试 → 实现代码 → 测试通过 → 提交
- **每个 Task 完成后 commit**: 保持小步提交
- **Subagent 驱动**: 每个 Task 由独立 subagent 执行 + review
