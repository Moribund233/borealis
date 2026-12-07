package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/molder/borealis/internal/dto"
)

// restoreTables 是恢复时要整体替换的表，按依赖从独立到关联排列。
//
// 刻意不包含 schema_migrations：迁移版本记录描述的是"当前这份代码在这个库上
// 跑到哪一步"，把备份里的旧版本号盖回来，下次启动会重复执行已应用的迁移。
// post_fts 也不在这里——它是 posts 的派生索引，恢复完 posts 后整表重建更可靠。
var restoreTables = []string{
	"categories",
	"tags",
	"posts",
	"projects",
	"post_tags",
	"project_tags",
	"assets",
	"site_configs",
	"admins",
}

// restoreSrcAlias 是被恢复文件在恢复期间的 ATTACH 别名。
const restoreSrcAlias = "restore_src"

// ErrInvalidRestoreSource 表示备份文件本身不可用：路径非法、文件不存在、结构完整
// 性检查不过、或缺关键表/管理员账号。这类错误是客户端选错了文件，handler 应当
// 按 400 返回而不是 500——服务端并没有出故障。
var ErrInvalidRestoreSource = errors.New("invalid restore source")

// invalidRestoreSource 把原因包装成可被 errors.Is 识别的 ErrInvalidRestoreSource。
//
// 包装保留原始原因，便于日志里看到具体是哪一项校验没过；对客户端展示的仍是
// 这句话本身（不含 SQL、路径等内部细节）。
func invalidRestoreSource(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidRestoreSource, fmt.Sprintf(format, args...))
}

// RestoreBackup 用指定的备份文件整体覆盖当前数据库，返回覆盖前的安全副本。
//
// 实现方式是 ATTACH 备份文件后在同一事务里逐表 DELETE + INSERT SELECT，而不是
// 替换磁盘上的 .db 文件：连接池里已打开的句柄指向原文件，直接换文件会让进程
// 继续读写一个已被移走的 inode，只有重启才能恢复。
//
// 执行顺序是有意的：先在事务外 ATTACH（SQLite 不允许在事务内 ATTACH），再
// BEGIN IMMEDIATE 拿写锁，然后逐表替换。写锁保证恢复期间没有别的写入插进来，
// 但**不阻塞读**——恢复过程中并发进来的读请求可能看到"一半新一半旧"的中间态。
// 因此这是运维动作，应避开访问高峰，不能当成在线的无损切换。
//
// 全部步骤跑在同一个 pinned 连接上：ATTACH 是连接级状态，用连接池的话下一条
// 语句可能落到另一个连接上，看不到别名。
func (s *AdminBackupService) RestoreBackup(fileName string) (*dto.BackupRestoreResult, error) {
	// 路径校验复用下载/删除那套穿越防护，语义一致
	backupPath, err := s.GetBackupPath(fileName)
	if err != nil {
		return nil, invalidRestoreSource("%s", err.Error())
	}
	if _, err := os.Stat(backupPath); err != nil {
		return nil, invalidRestoreSource("backup file not found: %s", fileName)
	}

	// 先给当前库留一份安全副本，恢复出错时还能退回去
	safety, err := s.CreateBackup()
	if err != nil {
		return nil, fmt.Errorf("failed to create pre-restore safety backup: %w", err)
	}

	sqlDB, err := s.db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to access database handle: %w", err)
	}

	// 整个恢复过程锁在一条连接上，ATTACH 的别名才对后续语句可见
	conn, err := sqlDB.Conn(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to acquire database connection: %w", err)
	}
	defer conn.Close()

	ctx := context.Background()

	// ATTACH 必须在事务外
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`ATTACH DATABASE ? AS %s`, restoreSrcAlias), backupPath); err != nil {
		return nil, invalidRestoreSource("not a valid database file: %s", fileName)
	}
	detached := false
	defer func() {
		if !detached {
			_, _ = conn.ExecContext(ctx, fmt.Sprintf(`DETACH DATABASE %s`, restoreSrcAlias))
		}
	}()

	if err := validateRestoreSource(ctx, conn); err != nil {
		return nil, err
	}

	// 逐表求列交集，避免备份文件列顺序与当前库不一致时 INSERT SELECT 错位
	type tablePlan struct {
		table   string
		columns []string
	}
	plans := make([]tablePlan, 0, len(restoreTables))
	for _, table := range restoreTables {
		cols, err := commonColumns(ctx, conn, table)
		if err != nil {
			return nil, err
		}
		plans = append(plans, tablePlan{table: table, columns: cols})
	}

	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return nil, fmt.Errorf("failed to start restore transaction: %w", err)
	}

	restoreErr := func() error {
		for _, plan := range plans {
			colList := quoteIdentifiers(plan.columns)
			if _, err := conn.ExecContext(ctx, fmt.Sprintf(`DELETE FROM main.%s`, quoteIdentifier(plan.table))); err != nil {
				return fmt.Errorf("failed to clear table %s: %w", plan.table, err)
			}
			stmt := fmt.Sprintf(
				`INSERT INTO main.%s (%s) SELECT %s FROM %s.%s`,
				quoteIdentifier(plan.table), colList, colList,
				restoreSrcAlias, quoteIdentifier(plan.table),
			)
			if _, err := conn.ExecContext(ctx, stmt); err != nil {
				return fmt.Errorf("failed to copy table %s: %w", plan.table, err)
			}
		}

		// FTS 是派生索引，整表重建而不是从备份里搬——旧索引里可能留着已删文章的条目
		if _, err := conn.ExecContext(ctx, `DELETE FROM main.post_fts`); err != nil {
			return fmt.Errorf("failed to clear search index: %w", err)
		}
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO main.post_fts(post_id, title, excerpt, content) SELECT id, title, excerpt, content FROM main.posts`,
		); err != nil {
			return fmt.Errorf("failed to rebuild search index: %w", err)
		}

		return nil
	}()

	if restoreErr != nil {
		// 回滚后数据库仍是恢复前的状态，安全副本只是兜底
		_, _ = conn.ExecContext(ctx, `ROLLBACK`)
		return nil, restoreErr
	}

	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		_, _ = conn.ExecContext(ctx, `ROLLBACK`)
		return nil, fmt.Errorf("failed to commit restore: %w", err)
	}

	// 显式 detach，失败不影响已提交的恢复结果
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`DETACH DATABASE %s`, restoreSrcAlias)); err == nil {
		detached = true
	}

	// 恢复换掉了全部内容，进程内缓存必须整体清掉
	s.invalidateCaches()

	return &dto.BackupRestoreResult{
		RestoredFrom:   fileName,
		SafetyBackup:   safety.FileName,
		RestoredTables: append([]string(nil), restoreTables...),
	}, nil
}

// validateRestoreSource 校验被恢复文件确实是本站的一份完整备份。
//
// 三项都不可省：integrity_check 抓半截写入的损坏文件；表存在性抓"随便选了一个
// sqlite 文件"；admins 非空抓"恢复完没人能登录"。任何一项不过都直接拒绝，
// 不做部分恢复——半份数据比不做更难收拾。
func validateRestoreSource(ctx context.Context, conn *sql.Conn) error {
	var integrity string
	if err := conn.QueryRowContext(ctx,
		fmt.Sprintf(`PRAGMA %s.integrity_check`, restoreSrcAlias)).Scan(&integrity); err != nil {
		return invalidRestoreSource("failed to verify backup integrity")
	}
	if !strings.EqualFold(integrity, "ok") {
		return invalidRestoreSource("backup integrity check failed: %s", integrity)
	}

	for _, table := range restoreTables {
		var count int
		row := conn.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM `+restoreSrcAlias+`.sqlite_master WHERE type = 'table' AND name = ?`, table)
		if err := row.Scan(&count); err != nil {
			return invalidRestoreSource("failed to inspect backup schema")
		}
		if count == 0 {
			return invalidRestoreSource("backup is missing required table: %s", table)
		}
	}

	// 恢复成一份没有管理员账号的库等于把自己锁在门外
	var adminCount int
	if err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM `+restoreSrcAlias+`.admins`).Scan(&adminCount); err != nil {
		return invalidRestoreSource("failed to count admins in backup")
	}
	if adminCount == 0 {
		return invalidRestoreSource("backup contains no admin accounts, refusing to restore")
	}

	return nil
}

// commonColumns 返回当前库与待恢复文件在 table 上共有的列名，按当前库的物理顺序。
//
// 用交集而不是直接 SELECT *：备份可能是更早或更晚的 schema，列数量与顺序都可能
// 不同。交集让"备份缺了新加的列"退化成该列取空值，而不是整次恢复失败。
// 交集为空说明两张表结构完全不兼容，属于该拒绝的情况。
func commonColumns(ctx context.Context, conn *sql.Conn, table string) ([]string, error) {
	current, err := tableColumns(ctx, conn, "main", table)
	if err != nil {
		return nil, err
	}
	backup, err := tableColumns(ctx, conn, restoreSrcAlias, table)
	if err != nil {
		return nil, err
	}

	backupSet := make(map[string]struct{}, len(backup))
	for _, c := range backup {
		backupSet[c] = struct{}{}
	}

	shared := make([]string, 0, len(current))
	for _, c := range current {
		if _, ok := backupSet[c]; ok {
			shared = append(shared, c)
		}
	}
	if len(shared) == 0 {
		return nil, invalidRestoreSource("table %s has no columns in common with the backup", table)
	}
	return shared, nil
}

// tableColumns 读取指定 schema 下某张表的列名。
//
// 列名来自 PRAGMA 而非硬编码，因此模型加字段后这里会自动跟上，不需要同步维护
// 一份列清单。schema 由本包内部常量给出，不接受外部输入，拼接是安全的。
func tableColumns(ctx context.Context, conn *sql.Conn, schema, table string) ([]string, error) {
	rows, err := conn.QueryContext(ctx, fmt.Sprintf(`PRAGMA %s.table_info(%s)`, schema, table))
	if err != nil {
		return nil, fmt.Errorf("failed to read columns of %s: %w", table, err)
	}
	defer rows.Close()

	var columns []string
	for rows.Next() {
		// PRAGMA table_info 的列依次是 cid, name, type, notnull, dflt_value, pk
		var (
			cid       int
			name      string
			colType   string
			notNull   int
			dfltValue sql.NullString
			pk        int
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); err != nil {
			return nil, fmt.Errorf("failed to scan column of %s: %w", table, err)
		}
		columns = append(columns, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate columns of %s: %w", table, err)
	}
	return columns, nil
}

// quoteIdentifier 给标识符加双引号，避免列名/表名撞上 SQL 关键字。
//
// 这里必须做：site_configs 有一列叫 group，是 SQLite 的保留字，不加引号
// INSERT 语句会直接语法错误。标志符全部来自 PRAGMA 或本包常量，不是外部输入。
func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// quoteIdentifiers 把一列标识符转成逗号分隔的已引用列表。
func quoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
}

// invalidateCaches 在恢复后清空全部进程内缓存。
//
// 恢复会整体换掉站点信息、导航与所有公开内容，任何保留的缓存条目都已经不对。
// 这里刻意不复用单个 service 的 invalidate：备份服务只持有 cache 引用，
// 没有理由让恢复路径依赖某个具体 service 的失效实现。
func (s *AdminBackupService) invalidateCaches() {
	if s.cache == nil {
		return
	}
	s.cache.Invalidate()
	s.cache.InvalidatePublic()
}
