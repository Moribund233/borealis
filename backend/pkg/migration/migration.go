package migration

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

// Run 按版本号顺序执行 migrations 目录下尚未执行的 *.up.sql 文件。
// 使用 schema_migrations 表记录已执行版本，天然幂等。
func Run(db *gorm.DB, migrationsDir string) error {
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}

	if err := ensureMigrationTable(db); err != nil {
		return fmt.Errorf("failed to create migration table: %w", err)
	}

	files, err := listUpMigrations(migrationsDir)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		slog.Warn("no migration files found", slog.String("dir", migrationsDir))
		return nil
	}

	for _, file := range files {
		applied, err := isApplied(db, file.version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		content, err := os.ReadFile(file.path)
		if err != nil {
			return fmt.Errorf("failed to read migration %s: %w", file.path, err)
		}

		sqls := splitStatements(string(content))
		err = db.Transaction(func(tx *gorm.DB) error {
			for _, stmt := range sqls {
				stmt = strings.TrimSpace(stmt)
				if stmt == "" {
					continue
				}
				if err := tx.Exec(stmt).Error; err != nil {
					return fmt.Errorf("migration %s failed: %w", file.name, err)
				}
			}
			return tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", file.version).Error
		})
		if err != nil {
			return err
		}

		slog.Info("migration applied", slog.Int("version", file.version), slog.String("file", file.name))
	}

	return nil
}

type migrationFile struct {
	version int
	name    string
	path    string
}

var migrationNameRegex = regexp.MustCompile(`^(\d+)_.*\.up\.sql$`)

func listUpMigrations(dir string) ([]migrationFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations dir: %w", err)
	}

	var files []migrationFile
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		matches := migrationNameRegex.FindStringSubmatch(name)
		if len(matches) != 2 {
			continue
		}
		version, err := strconv.Atoi(matches[1])
		if err != nil {
			continue
		}
		files = append(files, migrationFile{
			version: version,
			name:    name,
			path:    filepath.Join(dir, name),
		})
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].version < files[j].version
	})

	return files, nil
}

func ensureMigrationTable(db *gorm.DB) error {
	return db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY
	)`).Error
}

func isApplied(db *gorm.DB, version int) (bool, error) {
	var count int64
	err := db.Raw("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&count).Error
	return count > 0, err
}

// splitStatements 把迁移文件的 SQL 文本切分成可逐条执行的语句。
//
// 以行为单位处理：跳过空行与 "--" 开头的整行注释，遇到行尾为分号的行走完一条语句。
// 因此跨多行的语句会被完整保留（行间换行一并带入），但同一行内用分号连接的多条
// 语句不会被拆开；语句中的字符串字面量若在行尾带分号也会被误判为语句结束。
func splitStatements(content string) []string {
	lines := strings.Split(content, "\n")
	var result []string
	var builder strings.Builder

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") || trimmed == "" {
			continue
		}
		builder.WriteString(line)
		builder.WriteString("\n")
		if strings.HasSuffix(trimmed, ";") {
			result = append(result, builder.String())
			builder.Reset()
		}
	}

	if builder.Len() > 0 {
		result = append(result, builder.String())
	}
	return result
}
