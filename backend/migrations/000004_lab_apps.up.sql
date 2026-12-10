-- 实验室应用表。
--
-- 背景：实验室（/lab）用来挂载一个个独立的 Go WebAssembly 小应用。这些应用由
-- 管理员上传（zip 包），前台按 slug 挂载。应用产物是「内容」而不是「编译期常量」，
-- 所以需要一张表来记录元信息与启用状态——之前把它当成前端静态清单的结论，
-- 在「管理员可上传」这一需求出现后不再成立。
--
-- enabled 默认 FALSE 而不是 TRUE：上传的代码会在站点域名下执行，默认不上线，
-- 必须由管理员显式开启。这是故意的，不是漏写默认值。
--
-- 目录布局：每个应用解压到 <LAB_APPS_DIR>/<slug>/ 下，slug 同时是 URL 段，
-- 因此 slug 只允许小写字母、数字与连字符（由 service 层校验，数据库只管唯一）。
CREATE TABLE IF NOT EXISTS lab_apps (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    deleted_at DATETIME,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    entry_file TEXT NOT NULL DEFAULT 'index.html',
    -- go_version 是上传时从 wasm 二进制里读出的产物版本（如 go1.26.8），
    -- 用于排查「wasm 与 wasm_exec.js 版本不匹配」这类极难定位的问题。
    go_version TEXT,
    -- size 是 bundle 解压后的总字节数，供后台展示与配额判断。
    size INTEGER NOT NULL DEFAULT 0,
    -- uploaded_by 记录上传的管理员 id，便于审计谁引入了这段可执行代码。
    uploaded_by TEXT
);

-- 前台列表固定按「已启用 + 创建时间倒序」查询，建联合索引。
CREATE INDEX IF NOT EXISTS idx_lab_apps_enabled_created ON lab_apps(enabled, created_at DESC);
