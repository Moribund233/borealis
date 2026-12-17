DROP INDEX IF EXISTS idx_comments_parent_id;
ALTER TABLE comments DROP COLUMN is_webmaster;
ALTER TABLE comments DROP COLUMN reply_to;
ALTER TABLE comments DROP COLUMN parent_id;
