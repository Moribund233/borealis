# Borealis API 接口契约

本文档描述 Borealis 后端提供的所有 HTTP 接口，包括公开 API 与管理后台 API。

- **Base URL**：`http://localhost:8080`（开发环境）
- **数据格式**：所有请求与响应均为 `application/json`，除非特别说明。
- **统一响应结构**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

- `code`：`0` 表示成功，非零时与 HTTP 状态码一致。
- `message`：成功时为 `"ok"` 或自定义消息，错误时为错误描述。
- `data`：业务数据，错误时通常为空。

---

## 认证说明

管理后台 API 使用 JWT Bearer Token 认证：

```http
Authorization: Bearer <access_token>
```

Token 通过 `POST /api/admin/login` 获取，返回字段包含：

- `access_token`：访问令牌，有效期由 `JWT_EXPIRE_HOURS` 控制（默认 24 小时）。
- `refresh_token`：刷新令牌，通过 `POST /api/admin/refresh` 换取新的令牌对。

---

## 错误码

| HTTP 状态码 | 含义 |
|-------------|------|
| 200 | 请求成功 |
| 400 | 请求参数错误 |
| 401 | 未认证或 Token 无效/过期 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

---

## 一、公开 API

### 1.1 站点信息

#### `GET /api/site`

返回站点基本信息。

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "title": "~/dev/blog",
    "description": "Full-Stack Engineer",
    "version": "v2.4.1",
    "path": {
      "user": "dev",
      "host": "nexus",
      "dir": "~/blog"
    },
    "author": {
      "name": "Nexus Chen",
      "handle": "@nexus_dev",
      "role": "Full-Stack Engineer",
      "bio": "...",
      "location": "Remote · Shanghai",
      "email": "hello@example.com",
      "reading": "DDIA",
      "listening": "Lo-fi Beats",
      "status": "Shipping v2.5",
      "avatar": ""
    },
    "stats": {
      "posts": "42",
      "reads": "128k",
      "projects": "12",
      "stars": "2.4k"
    },
    "social": [
      { "label": "GitHub", "url": "https://github.com" },
      { "label": "Twitter", "url": "https://twitter.com" },
      { "label": "RSS", "url": "/rss.xml" },
      { "label": "Mail", "url": "mailto:hello@example.com" }
    ],
    "techStack": [
      { "name": "TypeScript", "level": 95 }
    ],
    "bootLines": [
      "[ OK ] Starting nexus.blog kernel..."
    ],
    "projectStats": {
      "total": "12",
      "stars": "2.4k",
      "forks": "340",
      "contributors": "86"
    },
    "ghStats": {
      "repos": 24,
      "stars": 2845,
      "forks": 340,
      "contributions": 1247,
      "openIssues": 12,
      "openPRs": 4
    },
    "languages": [
      { "name": "Go", "pct": 35, "color": "#00ADD8" }
    ],
    "topRepos": [
      { "name": "scheduler", "stars": "1.2k" }
    ]
  }
}
```

### 1.2 贡献日历

#### `GET /api/contribution`

返回 GitHub 贡献日历数据。数据来源为 `gh-calendar.rschristian.dev`，每 6 小时自动刷新一次。

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "total": 339,
    "contributions": [
      [
        { "date": "2025-06-29", "count": 0, "intensity": "0" },
        { "date": "2025-06-30", "count": 0, "intensity": "0" }
      ]
    ],
    "updatedAt": "2026-06-30T10:00:00Z"
  }
}
```

**响应字段**：

| 字段 | 类型 | 说明 |
|------|------|------|
| total | int | 最近一年总贡献次数 |
| contributions | [][]object | 按周分组的贡献数据，每组合 7 天 |
| contributions[][].date | string | 日期 `yyyy-MM-dd` |
| contributions[][].count | int | 当日贡献次数 |
| contributions[][].intensity | string | 贡献等级 `0`~`4` |
| updatedAt | string | 数据缓存时间 (UTC ISO 8601) |

---

### 1.3 导航数据

#### `GET /api/navigation`

返回站点导航配置。

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "explorer": [
      { "label": "posts/", "path": "/", "badge": "42" },
      { "label": "projects/", "path": "/projects", "badge": "12" }
    ],
    "links": [
      { "label": "rss.xml", "path": "/rss.xml" }
    ]
  }
}
```

### 1.3 站点统计

#### `GET /api/stats`

返回站点统计数字。

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "posts": "42",
    "reads": "12K",
    "projects": "12",
    "stars": "1.2K"
  }
}
```

### 1.4 标签列表

#### `GET /api/tags`

返回所有标签。

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": [
    { "label": "Rust", "className": "rust" },
    { "label": "React", "className": "react" }
  ]
}
```

### 1.5 分类列表

#### `GET /api/categories`

返回所有分类。

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": [
    { "label": "Architecture", "color": "#3b82f6", "count": 5, "isNew": false }
  ]
}
```

---

## 二、文章相关 API

### 2.1 文章列表

#### `GET /api/posts`

**查询参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| tag | string | 否 | 按标签筛选 |
| sort | string | 否 | 排序方式：`latest`（默认）、`popular`、`oldest` |
| page | int | 否 | 页码，默认 1 |
| size | int | 否 | 每页数量，默认 10，最大 100 |

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "id": "xxx",
        "slug": "distributed-scheduler",
        "num": "042",
        "title": "我如何用 Rust 重写 Node.js 服务",
        "excerpt": "一次真实的性能优化之旅...",
        "date": "2025-01-18",
        "readTime": "12 min",
        "published": true,
        "tags": [{ "label": "Rust", "className": "rust" }]
      }
    ],
    "total": 5,
    "page": 1,
    "size": 10
  }
}
```

### 2.2 文章详情

#### `GET /api/posts/:slug`

**路径参数**：

- `:slug`：文章 slug

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": "xxx",
    "slug": "distributed-scheduler",
    "num": "042",
    "title": "我如何用 Rust 重写 Node.js 服务",
    "excerpt": "...",
    "date": "2025-01-18",
    "readTime": "12 min",
    "published": true,
    "tags": [],
    "content": "# Markdown 正文"
  }
}
```

### 2.3 特色文章

#### `GET /api/posts/featured`

返回 Featured 文章。不存在时返回 `data: null`。

### 2.4 相关文章

#### `GET /api/posts/:slug/related`

**查询参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| limit | int | 否 | 返回数量，默认 4 |

### 2.5 上一篇/下一篇

#### `GET /api/posts/:slug/prev-next`

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "prev": { "slug": "prev-post", "title": "上一篇标题" },
    "next": { "slug": "next-post", "title": "下一篇标题" }
  }
}
```

---

## 三、项目相关 API

### 3.1 项目列表

#### `GET /api/projects`

**查询参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| language | string | 否 | 按编程语言筛选 |

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": [
    {
      "id": "xxx",
      "slug": "borealis",
      "name": "Borealis",
      "description": "...",
      "stars": 128,
      "language": "Go",
      "langColor": "#00ADD8",
      "tags": [],
      "icon": "...",
      "iconGradient": "...",
      "featured": true,
      "updatedAt": "2025-01-18",
      "links": [{ "label": "GitHub", "url": "..." }]
    }
  ]
}
```

### 3.2 特色项目

#### `GET /api/projects/featured`

返回 Featured 项目。不存在时返回 `data: null`。

---

## 四、归档

### 4.1 归档数据

#### `GET /api/archive`

返回按年月分组的文章归档。

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": [
    {
      "year": 2025,
      "months": [
        {
          "month": "January",
          "entries": [
            {
              "date": "01-18",
              "title": "文章标题",
              "slug": "post-slug",
              "tags": [],
              "readTime": "12 min",
              "dotColor": "cyan"
            }
          ]
        }
      ]
    }
  ]
}
```

---

## 五、RSS

### 5.1 RSS 订阅

#### `GET /rss.xml`

返回 RSS 2.0 XML，包含最近 20 篇已发布文章。

**Content-Type**：`application/rss+xml; charset=utf-8`

**响应示例**：

```xml
<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>~/dev/blog</title>
    <link>https://example.com</link>
    <description>Full-Stack Engineer</description>
    <lastBuildDate>Wed, 30 Jun 2026 00:00:00 UTC</lastBuildDate>
    <item>
      <title>我如何用 Rust 重写 Node.js 服务，性能提升 40 倍</title>
      <link>https://example.com/posts/distributed-scheduler</link>
      <description>...</description>
      <pubDate>Sat, 18 Jan 2025 00:00:00 UTC</pubDate>
      <guid>https://example.com/posts/distributed-scheduler</guid>
    </item>
  </channel>
</rss>
```

---

## 六、管理后台 API

### 6.1 认证

#### `POST /api/admin/login`

管理员登录。

**请求体**：

```json
{
  "username": "admin",
  "password": "YourStrongPassword"
}
```

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "admin_id": "xxx",
    "username": "admin",
    "role": "owner",
    "access_token": "...",
    "refresh_token": "...",
    "expires_in": 86400
  }
}
```

#### `POST /api/admin/refresh`

使用刷新令牌获取新的令牌对。

**请求体**：

```json
{
  "refresh_token": "..."
}
```

#### `POST /api/admin/logout`

登出（当前为无状态 JWT，服务端仅返回成功）。

**请求头**：`Authorization: Bearer <access_token>`

#### `GET /api/admin/profile`

获取当前登录管理员信息。

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "admin_id": "xxx",
    "username": "admin",
    "role": "owner"
  }
}
```

#### `PUT /api/admin/password`

当前登录管理员修改自己的密码。

**请求头**：`Authorization: Bearer <access_token>`

**请求体**：

```json
{
  "old_password": "CurrentPassword123",
  "new_password": "NewPassword123"
}
```

**校验规则**：

- `old_password`：必填
- `new_password`：必填，最少 6 位

**响应示例**：

```json
{
  "code": 0,
  "message": "password updated",
  "data": null
}
```

---

### 6.2 仪表盘

#### `GET /api/admin/dashboard`

返回仪表盘统计数据。

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "stats": {
      "total_posts": 10,
      "published_posts": 7,
      "draft_posts": 3,
      "featured_posts": 1,
      "total_projects": 5,
      "featured_projects": 1,
      "total_tags": 12,
      "total_categories": 4,
      "total_views": 1234
    },
    "recent_posts": [
      { "id": "xxx", "slug": "...", "title": "...", "date": "...", "status": "published" }
    ],
    "recent_projects": [
      { "id": "xxx", "slug": "...", "name": "...", "updated": "..." }
    ],
    "todo": {
      "drafts_without_cover": 2
    }
  }
}
```

---

### 6.3 文章管理

#### `GET /api/admin/posts`

管理员文章列表。

**查询参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| search | string | 否 | 标题/摘要搜索 |
| status | string | 否 | `draft` / `published` |
| tag | string | 否 | 按标签筛选 |
| date_from | string | 否 | 起始日期 `yyyy-MM-dd` |
| date_to | string | 否 | 结束日期 `yyyy-MM-dd` |
| sort | string | 否 | 排序字段 |
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页数量 |

**响应字段**：`AdminPostListItem`

- `id`, `slug`, `num`, `title`, `excerpt`, `date`, `read_time`, `status`, `featured`, `topped`, `views`, `cover_url`, `tags`, `created_at`, `updated_at`

#### `GET /api/admin/posts/:id`

文章详情，返回 `AdminPostDetail`（含 `content` 与 `category_id`）。

#### `POST /api/admin/posts`

创建文章。

**请求体**：`CreatePostRequest`

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 是 | 标题 |
| slug | string | 否 | 自定义 slug，为空时自动生成 |
| num | string | 否 | 编号 |
| excerpt | string | 否 | 摘要 |
| content | string | 否 | Markdown 正文 |
| date | string | 否 | `yyyy-MM-dd` |
| read_time | string | 否 | 阅读时长 |
| status | string | 否 | `draft` / `published` |
| featured | bool | 否 | 是否 Featured |
| topped | bool | 否 | 是否置顶 |
| cover_url | string | 否 | 封面 URL |
| category_id | string | 否 | 分类 ID |
| tag_ids | []string | 否 | 关联标签 ID 列表 |

#### `PUT /api/admin/posts/:id`

更新文章。

**请求体**：`UpdatePostRequest`，字段同 `CreatePostRequest`。

#### `DELETE /api/admin/posts/:id`

删除文章。

#### `POST /api/admin/posts/:id/publish`

发布文章。

#### `POST /api/admin/posts/:id/unpublish`

下线文章。

#### `POST /api/admin/posts/:id/feature`

设为 Featured。

#### `POST /api/admin/posts/:id/unfeature`

取消 Featured。

#### `POST /api/admin/posts/:id/pin`

置顶文章。

#### `POST /api/admin/posts/:id/unpin`

取消置顶。

---

### 6.4 项目管理

#### `GET /api/admin/projects`

管理员项目列表。

**查询参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| search | string | 否 | 名称/描述搜索 |
| language | string | 否 | 按语言筛选 |
| featured | string | 否 | `true` / `false` |
| tag | string | 否 | 按标签筛选 |
| sort | string | 否 | 排序字段 |
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页数量 |

**响应字段**：`AdminProjectListItem`

- `id`, `slug`, `name`, `description`, `stars`, `language`, `lang_color`, `icon`, `icon_gradient`, `featured`, `updated_at`, `tags`, `links`

#### `GET /api/admin/projects/:id`

项目详情，返回 `AdminProjectDetail`（含 `category_id`）。

#### `POST /api/admin/projects`

创建项目。

**请求体**：`CreateProjectRequest`

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 项目名称 |
| slug | string | 否 | 自定义 slug |
| description | string | 否 | 描述 |
| stars | int64 | 否 | Star 数 |
| language | string | 否 | 编程语言 |
| lang_color | string | 否 | 语言颜色 |
| icon | string | 否 | 图标 |
| icon_gradient | string | 否 | 图标渐变 |
| featured | bool | 否 | 是否 Featured |
| links | []AdminProjectLink | 否 | 外部链接 |
| category_id | string | 否 | 分类 ID |
| tag_ids | []string | 否 | 关联标签 ID 列表 |

#### `PUT /api/admin/projects/:id`

更新项目。

**请求体**：`UpdateProjectRequest`，字段同 `CreateProjectRequest`。

#### `DELETE /api/admin/projects/:id`

删除项目。

#### `POST /api/admin/projects/:id/feature`

设为 Featured。

#### `POST /api/admin/projects/:id/unfeature`

取消 Featured。

---

### 6.5 标签管理

#### `GET /api/admin/tags`

标签列表。

**查询参数**：search, sort, page, page_size

**响应字段**：`AdminTagListItem`

- `id`, `label`, `class_name`, `color`

#### `GET /api/admin/tags/:id`

标签详情，返回 `AdminTagDetail`（含 `post_count`, `project_count`）。

#### `POST /api/admin/tags`

创建标签。

**请求体**：`CreateTagRequest`

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| label | string | 是 | 标签名 |
| class_name | string | 否 | CSS 类名 |
| color | string | 否 | 颜色 |

#### `PUT /api/admin/tags/:id`

更新标签。

**请求体**：`UpdateTagRequest`，字段同 `CreateTagRequest`。

#### `DELETE /api/admin/tags/:id`

删除标签。若标签仍被文章或项目引用，操作会失败。

---

### 6.6 资源管理

#### `POST /api/admin/upload`

上传文件，支持单文件/多文件。

**请求体**：`multipart/form-data`

- 字段名：`files`（多文件）或 `file`（单文件兼容）

**响应字段**：`AdminAssetItem` 数组

- `id`, `file_name`, `file_key`, `url`, `mime_type`, `size`, `storage_type`, `uploaded_by`, `created_at`

#### `GET /api/admin/assets`

资源列表。

**查询参数**：search, mime_type, sort, page, page_size

**响应字段**：`AdminAssetPagination`

#### `DELETE /api/admin/assets/:id`

删除资源，同时删除本地磁盘文件。

#### 公开资源访问

- `GET /uploads/:path`：静态文件服务
- `GET /api/assets/:file_key`：按 file_key 访问资源

---

### 6.7 站点配置

#### `GET /api/admin/site`

返回完整站点配置。

**响应字段**：`AdminSiteConfig`

- `title`, `description`, `version`
- `path`：`user`, `host`, `dir`
- `author`：`name`, `handle`, `role`, `bio`, `location`, `email`, `reading`, `listening`, `status`, `avatar`
- `stats`：`posts`, `reads`, `projects`, `stars`
- `social`：`[]{ label, url }`
- `techStack`：`[]{ name, level }`
- `bootLines`：`[]string`
- `projectStats`：`total`, `stars`, `forks`, `contributors`
- `ghStats`：`repos`, `stars`, `forks`, `contributions`, `openIssues`, `openPRs`
- `languages`：`[]{ name, pct, color }`
- `topRepos`：`[]{ name, stars }`

#### `PUT /api/admin/site`

更新站点配置。

**请求体**：`AdminSiteConfig`，结构同 GET 响应。

更新后会自动刷新 `SiteCache`，公开 `GET /api/site` 即时生效。

---

### 6.8 导航配置

#### `GET /api/admin/navigation`

返回导航配置。

**响应字段**：`AdminNavigation`

- `explorer`：`[]{ label, path, badge }`
- `links`：`[]{ label, path, badge }`

#### `PUT /api/admin/navigation`

更新导航配置。

**请求体**：`AdminNavigation`，结构同 GET 响应。

更新后会自动刷新 `SiteCache`，公开 `GET /api/navigation` 即时生效。

---

### 6.9 系统设置

#### `GET /api/admin/settings`

返回系统级设置。

**响应字段**：`AdminSystemSettings`

- `seo`：`title`, `description`, `keywords`
- `rss`：`bool`
- `comments`：`bool`
- `backup`：`bool`

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "seo": {
      "title": "~/dev/blog",
      "description": "Full-Stack Engineer",
      "keywords": "blog, engineering, full-stack"
    },
    "rss": true,
    "comments": true,
    "backup": false
  }
}
```

#### `PUT /api/admin/settings`

更新系统设置。

**请求体**：`AdminSystemSettings`，结构同 GET 响应。

**响应示例**：

```json
{
  "code": 0,
  "message": "settings updated",
  "data": null
}
```

---

### 6.10 贡献日历管理

#### `GET /api/admin/contribution`

返回贡献日历的缓存状态。

**请求头**：`Authorization: Bearer <access_token>`

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "username": "Moribund233",
    "total": 339,
    "cachedAt": "2026-06-30T10:00:00Z",
    "nextRefresh": "2026-06-30 16:00:00",
    "autoRefresh": true
  }
}
```

#### `POST /api/admin/contribution/refresh`

手动触发贡献日历数据刷新。立即从 `gh-calendar.rschristian.dev` 拉取最新数据并更新缓存。

**请求头**：`Authorization: Bearer <access_token>`

**响应示例**：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "total": 339,
    "contributions": [...],
    "updatedAt": "2026-06-30T10:05:00Z"
  }
}
```

---

## 七、通用说明

### 7.1 认证保护范围

以下路由需要 `Authorization: Bearer <token>`：

- `POST /api/admin/logout`
- `GET /api/admin/profile`
- `PUT /api/admin/password`
- `GET /api/admin/dashboard`
- `/api/admin/posts/*`
- `/api/admin/projects/*`
- `/api/admin/tags/*`
- `POST /api/admin/upload`
- `GET /api/admin/assets`
- `DELETE /api/admin/assets/:id`
- `GET /api/admin/site`
- `PUT /api/admin/site`
- `GET /api/admin/navigation`
- `PUT /api/admin/navigation`
- `GET /api/admin/settings`
- `PUT /api/admin/settings`
- `GET /api/admin/contribution`
- `POST /api/admin/contribution/refresh`

### 7.2 待实现接口

当前后端公开 API 与管理后台 API 已覆盖 roadmap 中全部高优先级功能，剩余主要为部署与前端对接任务：

- 文件上传与资源访问集成测试
- `Dockerfile` / `docker-compose.yml`（可选）
- 前端接入：替换 mock API、tabs 筛选、Markdown 渲染、错误处理与 baseURL 配置

---

*文档版本：2026-06-30 | 新增 §1.2 贡献日历公开 API、§6.10 贡献日历管理*
