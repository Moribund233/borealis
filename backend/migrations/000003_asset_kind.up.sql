-- 资源用途标记。
--
-- 背景：资源库既存文章封面、项目图标，也存壁纸。后台需要一个维度把壁纸筛出来
-- 给前台选择器用，否则只能靠文件名或 MIME 猜。
--
-- 用 TEXT 而非整数枚举：新增用途时不用改表结构，且失败时能看出原始值。
-- 默认 'general' 让存量数据自动落到"通用资源"，不需要回填。
--
-- 值约定（与 Go 侧 model.AssetKind 一致）：
--   general  — 通用资源（文章封面、项目图标、附件等）
--   wallpaper — 壁纸，供前台壁纸选择器使用
ALTER TABLE assets ADD COLUMN kind TEXT NOT NULL DEFAULT 'general';

-- 按用途筛选是后台列表的主路径（壁纸筛选），建索引。
-- 与 created_at 组成联合索引，因为列表默认按上传时间倒序翻页。
CREATE INDEX IF NOT EXISTS idx_assets_kind_created ON assets(kind, created_at DESC);
