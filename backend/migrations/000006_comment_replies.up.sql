-- 评论回复（楼中楼）与站长回复标识
-- parent_id 恒指向顶层评论，回复回复时会被压平，避免无限嵌套；
-- reply_to 是实际被回复者的昵称快照，用于「回复 @某人」。
ALTER TABLE comments ADD COLUMN parent_id TEXT;
ALTER TABLE comments ADD COLUMN reply_to TEXT;
ALTER TABLE comments ADD COLUMN is_webmaster BOOLEAN NOT NULL DEFAULT FALSE;
CREATE INDEX IF NOT EXISTS idx_comments_parent_id ON comments(parent_id);
