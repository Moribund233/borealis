-- 评论表
CREATE TABLE IF NOT EXISTS comments (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    deleted_at DATETIME,
    post_id TEXT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    author TEXT NOT NULL,
    email TEXT,
    content TEXT NOT NULL,
    is_approved BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_comments_post_id ON comments(post_id);
CREATE INDEX IF NOT EXISTS idx_comments_is_approved ON comments(is_approved);

-- 文章全文搜索（FTS5）虚拟表
-- 使用独立 FTS5 表（非 external content），通过 post_id 关联
CREATE VIRTUAL TABLE IF NOT EXISTS post_fts USING fts5(
    post_id UNINDEXED,
    title,
    excerpt,
    content,
    tokenize='unicode61'
);
