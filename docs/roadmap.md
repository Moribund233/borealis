# Borealis Development Roadmap

## Phase 1–10: Frontend (Completed)
前端部分已基本完成，主要内容包括：

- **工程搭建**：React + TypeScript + Tailwind CSS + react-router + react-query + framer-motion
- **数据层**：常量/导航/类型定义、`src/services/api.ts` 假数据 API
- **布局外壳**：ShellLayout、Titlebar、Sidebar、Statusbar、RightPanel、移动端抽屉面板
- **页面实现**：Home、Article、Archive、Projects
- **动效系统**：BootScreen、页面过渡、鼠标光晕、卡片悬停、阅读进度、交错入场
- **骨架屏**：PostCard / Article / ProjectCard / Sidebar / RightPanel
- **响应式与视觉细节**：断点适配、滚动条、选中色、emoji 图标替换为 Lucide、溢出修复

---

## Phase 11: Go Backend

### 11.1 需求与接口契约
- [ ] 基于现有页面功能梳理后端需求
  - 站点全局信息：`SITE` 中的标题、作者、社交链接、统计、技术栈、boot lines、项目统计、语言分布、热门仓库
  - 导航数据：`ROUTES` + `NAV` 中的 EXPLORER / CATEGORIES / ARCHIVE_LINKS / LINKS
  - 首页：文章列表、latest/popular/tagged/series 筛选（UI 已存在但 mock 未实现）、Featured Post
  - 文章页：按 slug 查详情、正文 content、元数据、上一篇/下一篇、相关文章、右侧栏目录与阅读进度数据
  - 归档页：按年月分组、年份统计、分类统计、热门标签
  - 项目页：项目列表、Featured Project、按标签/语言筛选、GitHub 风格统计
- [ ] 对照 `web/src/types/index.ts` 与 `web/src/services/api.tsx` 确定 DTO / Entity 结构
- [ ] 输出 `api-contract.md` 作为前后端契约

### 11.2 新增站长后台（Admin Dashboard）
前端尚未实现，后端需先行规划并提供完整 API：
- [ ] **认证模块**：管理员登录 / Token 刷新 / 登出 / 密码修改
- [ ] **仪表盘**：文章/项目/标签/阅读量统计、最近发布、待办提醒
- [ ] **文章管理**：
  - 列表（分页、搜索、按状态/标签/日期筛选）
  - 创建 / 编辑 / 删除
  - 上传 Markdown 文件或在线编辑器保存
  - slug 唯一性校验与自动生成
  - 封面上传 / 正文中插图上传与管理
  - 发布 / 草稿 / 置顶 / 设置 Featured
- [ ] **项目管理**：CRUD、featured 设置、链接管理、图标/渐变配置
- [ ] **标签管理**：CRUD、className/颜色、文章/项目关联
- [ ] **资源管理**：图片/文件上传、列表、删除、获取访问 URL
- [ ] **站点配置**：作者信息、社交链接、统计数字、技术栈、boot lines、导航项
- [ ] **系统设置**：站点标题、SEO、RSS、评论开关、备份/导出

### 11.3 技术选型
- [ ] Web 框架：Gin
- [ ] 数据库：SQLite
- [ ] ORM / 查询：GORM
- [ ] 配置管理：环境变量 + `.env` 文件
- [ ] 日志：slog
- [ ] 认证：JWT（管理员后台）
- [ ] 文件存储：本地磁盘 / 对象存储（可配置）

### 11.4 项目结构搭建
- [ ] 初始化 Go module：`go mod init github.com/<user>/borealis`
- [ ] 目录结构：`cmd/server`、`internal/handler`、`internal/service`、`internal/repository`、`internal/model`、`internal/config`、`internal/middleware`、`pkg/...`
- [ ] 集成配置读取、日志、路由注册、JWT 中间件、优雅停机

### 11.5 数据库设计
- [x] 主键策略：所有业务表统一使用 `UUID v7` 作为主键
- [x] 核心表：posts、projects、tags、post_tags、project_tags、categories、assets、site_configs、admins
- [x] 索引设计（GORM tag 已配置 slug、status、featured、language、label、file_key 等索引）
- [ ] 归档视图/查询：基于 posts 表按年月聚合（业务查询阶段实现）
- [ ] 缓存策略：公开查询接口加内存缓存（业务查询阶段实现）
- [x] 版本化迁移：`migrations/*.up.sql` + `pkg/migration` 轻量级执行器
- [x] 准备 seed 数据，保证前端展示与现有 mock 一致

### 11.6 公开 API 实现（前端展示）
- [x] 站点与全局：`GET /api/site`、`GET /api/navigation`、`GET /api/stats`、`GET /api/tags`、`GET /api/categories`
- [x] 文章：`GET /api/posts`（分页/筛选/排序）、`GET /api/posts/:slug`、`GET /api/posts/featured`、`GET /api/posts/:slug/related`、`GET /api/posts/:slug/prev-next`
- [x] 项目：`GET /api/projects`（筛选）、`GET /api/projects/featured`
- [x] 归档：`GET /api/archive`
- [x] RSS：`GET /rss.xml`（占位实现）
- [x] 健康检查 / 404 统一处理

### 11.7 管理后台 API 实现（需认证）
- [x] 认证：`POST /api/admin/login`、`POST /api/admin/logout`、`POST /api/admin/refresh`、`GET /api/admin/profile`
- [x] 仪表盘：`GET /api/admin/dashboard`
- [x] 文章管理：`/api/admin/posts`（CRUD）、`POST /api/admin/posts/:id/publish|unpublish|feature|unfeature|pin|unpin`
- [x] 项目管理：`/api/admin/projects`（CRUD）、`POST /api/admin/projects/:id/feature`
- [x] 标签管理：`/api/admin/tags`（CRUD）
- [x] 资源管理：`POST /api/admin/upload`、`GET /api/admin/assets`、`DELETE /api/admin/assets/:id`
- [x] 站点配置：`GET /api/admin/site`、`PUT /api/admin/site`
- [x] 导航配置：`GET /api/admin/navigation`、`PUT /api/admin/navigation`
- [ ] 管理员账号：`/api/admin/users`（CRUD，可选）

### 11.8 前端接入
- [ ] 替换 `web/src/services/api.tsx` 中的 mock 实现为真实 HTTP 请求
- [ ] 实现未完成的 tabs 筛选（latest / popular / tagged / series）
- [ ] 文章正文从 API `content` 字段渲染（Markdown → HTML）
- [ ] 上一篇/下一篇、相关文章接真实数据
- [ ] 统一错误处理与加载状态
- [ ] 配置 API baseURL（开发 / 生产环境变量）
- [ ] 验证所有页面数据正常加载

### 11.9 测试与部署准备
- [x] 后端单元测试、handler 测试
- [x] 公开 API 集成测试脚本（PowerShell）
- [x] 管理后台认证 API 集成测试脚本（PowerShell，随 Admin 模块持续补充）
- [ ] 文件上传与资源访问测试
- [ ] `Dockerfile` 与 `docker-compose.yml`（可选）
- [ ] 最终前后端联调

---

## Phase 11.10 服务端下一步开发任务（Admin API）

当前公开 API（11.6）与基础数据层（11.5）已完成，服务端下一步重点为 **管理后台 API（11.7）**。按依赖顺序与实现颗粒度拆分为以下任务，建议按模块逐个交付：

### Step 1: 认证基础设施
- [x] 引入 JWT 工具包（`golang-jwt/jwt/v5`），封装 token 生成、解析、刷新逻辑（`pkg/jwt`）
- [x] 实现 `internal/middleware/auth.go`：
  - `AuthRequired()` Gin 中间件，校验 `Authorization: Bearer <token>`
  - 从 token 中提取 `admin_id`、`username`、`role` 并写入 `gin.Context`
  - 统一返回 `401/403` 标准化响应
- [x] 新增 DTO：`AdminLoginRequest`、`AdminLoginResponse`、`AdminRefreshRequest`
- [x] 新增 `AdminRepository`：按 username 查询管理员、更新 `last_login_at`
- [x] 新增 `AdminAuthService`：
  - `Login(username, password string)`：校验 bcrypt 密码，签发 access token + refresh token
  - `Refresh(refreshToken string)`：校验 refresh token 并重新签发 access token
  - `Logout(tokenID string)`：当前为无状态实现，返回成功即可
- [x] 注册公开路由：`POST /api/admin/login`、`POST /api/admin/refresh`
- [x] 注册受保护路由：`POST /api/admin/logout`、`GET /api/admin/profile`
- [x] 在 `seed.go` 中预置一个默认管理员（用户名/密码从环境变量读取，生产环境强制修改）
- [x] 单元测试：JWT 工具、Auth 中间件、Login/Refresh Service、AdminRepository

### Step 2: 仪表盘统计
- [x] 新增 `AdminDashboardService` + `AdminDashboardHandler`
- [x] 实现聚合查询：
  - 文章总数、已发布数、草稿数、Featured 数
  - 项目总数、Featured 数
  - 标签总数、分类总数
  - 总阅读量（`posts.views`）
  - 最近发布文章 Top 5
  - 最近更新项目 Top 5
  - 待办提醒：未配置封面的草稿数
- [x] 注册路由：`GET /api/admin/dashboard`
- [x] Service/Handler/Repository 单元测试与集成测试脚本补充

### Step 3: 文章管理 Admin API
- [x] 扩展 `PostRepository`：
  - 管理员列表查询（分页、搜索、按状态/标签/日期范围筛选）
  - 按 ID 查询完整字段（含 `content`、`status`、`featured`、`cover` 等）
  - 创建、更新、删除（硬删除）
  - slug 唯一性校验与自动生成（标题转 slug，冲突时追加数字后缀）
- [x] 新增 Admin Post DTO：`AdminPostListItem`、`AdminPostDetail`、`CreatePostRequest`、`UpdatePostRequest`
- [x] 新增 `AdminPostService`：
  - `List`、`GetByID`、`Create`、`Update`、`Delete`
  - `Publish(id)`、`Unpublish(id)`、`Feature(id, featured)`、`Pin(id, pinned)`
- [x] 新增 `AdminPostHandler`
- [x] 注册路由：
  - `GET /api/admin/posts`
  - `GET /api/admin/posts/:id`
  - `POST /api/admin/posts`
  - `PUT /api/admin/posts/:id`
  - `DELETE /api/admin/posts/:id`
  - `POST /api/admin/posts/:id/publish`
  - `POST /api/admin/posts/:id/unpublish`
  - `POST /api/admin/posts/:id/feature`
  - `POST /api/admin/posts/:id/unfeature`
  - `POST /api/admin/posts/:id/pin`
  - `POST /api/admin/posts/:id/unpin`
- [x] Service/Handler/Repository 单元测试 + PowerShell 集成测试脚本补充

### Step 4: 项目管理 Admin API
- [x] 扩展 `ProjectRepository`：管理员 CRUD、列表筛选
- [x] 新增 Admin Project DTO 与 `AdminProjectService`
- [x] 实现 `Feature`、链接/图标/渐变配置等业务方法
- [x] 新增 `AdminProjectHandler`
- [x] 注册路由：`/api/admin/projects`（CRUD）、`POST /api/admin/projects/:id/feature|unfeature`
- [x] 单元测试 + 集成测试脚本

### Step 5: 标签管理 Admin API
- [x] 扩展 `TagRepository`：CRUD、检查标签是否被引用
- [x] 新增 `AdminTagService` 与 `AdminTagHandler`
- [x] 注册路由：`/api/admin/tags`（CRUD）
- [x] 单元测试 + 集成测试脚本

### Step 6: 资源（上传）管理 Admin API
- [x] 实现本地文件上传：
  - `POST /api/admin/upload`：单文件/多文件上传，限制类型（图片/MD/通用文件）与大小
  - 生成唯一 `file_key`，保存至 `UPLOAD_DIR/yyyy/MM/file_key.ext`
  - 写入 `assets` 表（含原始文件名、URL、size、mime_type、uploader_id）
- [x] 新增 `AssetRepository` 与 `AdminAssetService`
- [x] 新增 `AdminAssetHandler`：
  - `GET /api/admin/assets`：分页列表
  - `DELETE /api/admin/assets/:id`：删除数据库记录与磁盘文件
- [x] 提供公开资源访问路由：`GET /uploads/:path` 与 `GET /api/assets/:file_key`
- [x] 单元测试 + 上传/访问集成测试脚本

### Step 7: 站点与导航配置 Admin API
- [x] 扩展 `SiteConfigRepository`：支持 key-value 批量读取与写入
- [x] 新增 `AdminSiteService` 与 `AdminSiteHandler`：
  - `GET /api/admin/site`：返回完整站点配置 JSON
  - `PUT /api/admin/site`：更新站点配置并刷新缓存
- [x] 新增 `AdminNavigationHandler`：
  - `GET /api/admin/navigation`：返回导航配置
  - `PUT /api/admin/navigation`：更新导航配置
- [x] 单元测试 + 集成测试脚本

### Step 8: 管理员账号管理（可选）
- [ ] 新增 `AdminUserService` 与 `AdminUserHandler`
- [ ] 实现：列表、创建、编辑角色、重置密码、删除
- [ ] 注册路由：`/api/admin/users`（CRUD）
- [ ] 仅 `owner` 角色可访问
- [ ] 单元测试 + 集成测试脚本

### Step 9: 管理后台 API 集成测试与联调准备
- [x] 编写 `backend/scripts/admin_integration_test.ps1`：覆盖登录、刷新、受保护接口访问、登出
- [x] 随着后续模块补充完整 Admin API 集成测试用例（文章/项目/标签/资源）
- [x] 补充文件上传与资源访问测试用例
- [ ] 输出 `docs/api-contract.md` 管理后台接口章节（若尚未输出）
- [x] 更新 `backend/.env.example`：补充默认管理员账号、JWT 相关说明

### 建议执行顺序
1. **Step 1 → Step 2**：先跑通认证与仪表盘，可快速验证 Admin 入口。
2. **Step 3 → Step 4 → Step 5**：内容管理核心模块，按文章→项目→标签顺序推进。
3. **Step 6**：资源管理依赖文章/项目编辑时的封面上传，可在文章管理完成后实现。
4. **Step 7**：站点配置独立模块，可与内容管理并行。
5. **Step 8**：管理员账号为可选，可放到站点配置之后。
6. **Step 9**：每完成一个模块即补充测试，最后统一跑通集成脚本。

---

## 当前状态（2026-06-29）

- **Step 7 站点与导航配置 Admin API 已完成**：
  - 后端实现：
    - `SiteConfigRepository.BatchSave` 批量 upsert
    - `SiteCache` 进程内缓存（站点信息 + 导航）
    - `AdminSiteService`、`AdminSiteHandler`
    - `AdminNavigationService`、`AdminNavigationHandler`
    - `SiteService` 改造：从 `site_configs` 读取 `social` 与 `navigation`，支持缓存与缺省回退
    - `seed.go` 补充默认 `social` 与 `navigation`
  - DTO：`admin_site_dto.go`
  - 路由：
    - 受保护 `GET/PUT /api/admin/site`、`GET/PUT /api/admin/navigation`
    - 公开 `GET /api/navigation` 自动读取管理员更新后的配置
  - 功能：站点配置结构化读写、导航配置结构化读写、更新后自动刷新缓存、公开接口即时生效
  - 测试覆盖：`site_config_repository_test.go`、`site_cache_test.go`、`site_service_test.go`、`admin_site_service_test.go`、`admin_navigation_service_test.go`、`admin_site_handler_test.go`、`admin_navigation_handler_test.go` 全部通过
  - 集成测试：`backend/scripts/admin_integration_test.ps1` 已补充站点配置/导航配置查询、更新、缓存刷新验证（8 个新检查点），当前共 41 个检查点全部通过
- **Seed 机制重构已完成（2026-06-29）**：
  - `backend/data/seed.sql` 成为初始数据唯一来源，由 `cmd/generate-seed` 生成并纳入版本控制。
  - `backend/internal/seed/seed.go` 移除所有硬编码 seed 数据，改为读取 SQL 文件并逐条执行；管理员账号仍由代码根据配置动态创建，避免密码明文入库。
  - 新增环境变量 `AUTO_SEED`（默认 `false`）控制数据库为空时是否自动 seed；`SEED_SQL_PATH`（默认 `./data/seed.sql`）指定 seed 文件路径。
  - 服务端支持 `-seed` 命令行标志强制重新 seed（会先清空相关表）。
  - `backend/internal/testutil/SeedTestDB` 自动指向 `backend/data/seed.sql`，单元测试与集成测试脚本均通过。
  - `backend/internal/seed/seed_test.go` 覆盖 force / auto-seed-empty / auto-seed-non-empty / auto-seed-disabled 四种场景。
- **下一步**：Step 8 管理员账号管理（可选，用户已指示暂不实现）或进入 Step 11.8 前端接入。建议根据当前阶段目标选择：
  - 若后续需要完整的多管理员支持，再进入 **Step 8 管理员账号管理**。
  - 若优先让前端对接已完成后端 API，则进入 **Step 11.8 前端接入**（替换 mock API、实现 tabs 筛选、Markdown 渲染等）。
