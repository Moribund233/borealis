-- 实验室应用的气泡评论。
--
-- 与文章评论（comments）分开：实验室按应用 slug 挂载，且评论要即时显示成
-- 聊天气泡，不经过审核——因此这里没有 is_approved 字段，事后处置由管理员
-- 删除记录完成。软删除沿用公共 Base，查询时自动排除。
CREATE TABLE IF NOT EXISTS lab_comments (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    deleted_at DATETIME,
    slug TEXT NOT NULL,
    author TEXT NOT NULL,
    content TEXT NOT NULL
);

-- 公开接口只按 slug 取最近若干条并按时间倒序，索引覆盖这一条路径。
CREATE INDEX IF NOT EXISTS idx_lab_comments_slug_created ON lab_comments(slug, created_at DESC);
