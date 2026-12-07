-- 回滚资源用途标记。
--
-- SQLite 3.35+ 支持 DROP COLUMN；更老的版本会报错，需要重建表。
-- 本项目随附的 glebarez/sqlite 已满足版本要求，直接 DROP 即可。
DROP INDEX IF EXISTS idx_assets_kind_created;
ALTER TABLE assets DROP COLUMN kind;
