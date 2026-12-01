package migrate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitStatements(t *testing.T) {
	content := `
-- 行注释里的分号 ; 不应拆语句
ALTER TABLE task ADD COLUMN note VARCHAR(64) COMMENT '带;分号的注释';

# 另一种行注释 ;
INSERT INTO task (name, note) VALUES ('a;b', 'c\"d'); /* 块注释 ; */
UPDATE task SET note = 'it''s ; ok' WHERE name = 'a;b';
SELECT /*!40101 SQL_NO_CACHE */ id FROM task;
`
	statements, err := SplitStatements(content)
	if err != nil {
		t.Fatalf("拆分失败: %v", err)
	}
	expected := []string{
		"ALTER TABLE task ADD COLUMN note VARCHAR(64) COMMENT '带;分号的注释'",
		`INSERT INTO task (name, note) VALUES ('a;b', 'c\"d')`,
		"UPDATE task SET note = 'it''s ; ok' WHERE name = 'a;b'",
		"SELECT /*!40101 SQL_NO_CACHE */ id FROM task",
	}
	if len(statements) != len(expected) {
		t.Fatalf("语句数不符: got %d, want %d: %#v", len(statements), len(expected), statements)
	}
	for i := range expected {
		if statements[i] != expected[i] {
			t.Errorf("第 %d 条语句不符:\n got: %s\nwant: %s", i+1, statements[i], expected[i])
		}
	}
}

func TestSplitStatementsRejectsUnterminatedQuote(t *testing.T) {
	if _, err := SplitStatements("SELECT 'abc"); err == nil {
		t.Fatal("未闭合的字符串应报错")
	}
}

func TestLoadSortsAndChecksNames(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("000002_second.sql", "SELECT 2;")
	write("000001_first.sql", "-- 注释\nSELECT 1;")
	write("notes.txt", "not a migration")
	if err := os.Mkdir(filepath.Join(dir, "runbooks"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join("runbooks", "000003_fixture.sql"), "SELECT 3;")

	migrations, err := Load(dir)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if len(migrations) != 2 {
		t.Fatalf("迁移文件数不符: got %d", len(migrations))
	}
	if migrations[0].Version != "000001" || migrations[1].Version != "000002" {
		t.Fatalf("未按版本号排序: %#v", migrations)
	}
	if len(migrations[0].Statements) != 1 || migrations[0].Statements[0] != "SELECT 1" {
		t.Fatalf("语句解析不符: %#v", migrations[0].Statements)
	}
	if len(migrations[0].Checksum) != 64 {
		t.Fatalf("校验值长度不符: %s", migrations[0].Checksum)
	}

	write("bad_name.sql", "SELECT 9;")
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "不符合规范") {
		t.Fatalf("非法文件名应报错, got %v", err)
	}
}

func TestLoadMultipleDirs(t *testing.T) {
	legacyDir := t.TempDir()
	serviceDir := t.TempDir()
	write := func(dir, name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("SELECT 1;"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(legacyDir, "000001_legacy.sql")
	write(serviceDir, "000002_service.sql")

	migrations, err := Load(legacyDir, serviceDir)
	if err != nil {
		t.Fatalf("多目录 Load 失败: %v", err)
	}
	if len(migrations) != 2 || migrations[0].Version != "000001" || migrations[1].Version != "000002" {
		t.Fatalf("多目录合并结果不符: %#v", migrations)
	}
	if migrations[0].Path != filepath.Join(legacyDir, "000001_legacy.sql") ||
		migrations[1].Path != filepath.Join(serviceDir, "000002_service.sql") {
		t.Fatalf("迁移文件路径不符: %#v", migrations)
	}

	write(serviceDir, "000001_duplicate.sql")
	if _, err := Load(legacyDir, serviceDir); err == nil || !strings.Contains(err.Error(), "重复") {
		t.Fatalf("跨目录重复版本号应报错, got %v", err)
	}
}

func TestLoadRealMigrations(t *testing.T) {
	migrations, err := Load(filepath.Join("..", "..", "manifest", "sql"))
	if err != nil {
		t.Fatalf("解析项目迁移目录失败: %v", err)
	}
	if len(migrations) < 10 {
		t.Fatalf("迁移文件数异常: %d", len(migrations))
	}
	for _, migration := range migrations {
		if len(migration.Statements) == 0 {
			t.Errorf("迁移 %s 未解析出语句", migration.Name)
		}
	}
}
