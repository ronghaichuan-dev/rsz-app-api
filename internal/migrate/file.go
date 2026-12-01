// Package migrate 提供基于 manifest/sql 目录的 SQL 迁移执行能力。
package migrate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Migration 表示一个待执行的 SQL 迁移文件。
type Migration struct {
	Version    string   // 六位版本号，取自文件名前缀
	Name       string   // 文件名
	Path       string   // 文件绝对路径
	Checksum   string   // 原始文件内容的 SHA256
	Statements []string // 按顺序拆分的 SQL 语句（不含分号与注释）
}

var migrationFileNameRE = regexp.MustCompile(`^(\d{6})_([A-Za-z0-9][A-Za-z0-9_-]*)\.sql$`)

// Load 读取一个或多个目录下的迁移文件，按版本号升序返回。
// 多目录用于兼容历史平铺目录与服务专属子目录；版本号跨目录重复时报错。
// 子目录（例如 runbooks）不参与迁移；文件名不符合六位编号规范时直接报错。
func Load(dirs ...string) ([]Migration, error) {
	if len(dirs) == 0 {
		return nil, fmt.Errorf("未指定迁移目录")
	}

	migrations := make([]Migration, 0)
	seen := make(map[string]string)
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, fmt.Errorf("读取迁移目录 %s 失败: %w", dir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
				continue
			}
			matches := migrationFileNameRE.FindStringSubmatch(entry.Name())
			if matches == nil {
				return nil, fmt.Errorf("迁移文件名 %s 不符合规范，应为 000001_业务说明.sql（六位编号）", entry.Name())
			}
			version := matches[1]
			path := filepath.Join(dir, entry.Name())
			if previous, ok := seen[version]; ok {
				return nil, fmt.Errorf("迁移版本号 %s 重复：%s 与 %s", version, previous, path)
			}
			seen[version] = path

			content, err := os.ReadFile(path)
			if err != nil {
				return nil, fmt.Errorf("读取迁移文件 %s 失败: %w", path, err)
			}
			statements, err := SplitStatements(string(content))
			if err != nil {
				return nil, fmt.Errorf("解析迁移文件 %s 失败: %w", path, err)
			}
			sum := sha256.Sum256(content)
			migrations = append(migrations, Migration{
				Version:    version,
				Name:       entry.Name(),
				Path:       path,
				Checksum:   hex.EncodeToString(sum[:]),
				Statements: statements,
			})
		}
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})
	return migrations, nil
}

// SplitStatements 将 SQL 文件拆分为可逐条执行的语句。
// 会跳过 --、# 与 /* */ 注释，并保留字符串、反引号标识符中的分号。
func SplitStatements(content string) ([]string, error) {
	const (
		stateNormal = iota
		stateSingleQuote
		stateDoubleQuote
		stateBacktick
		stateLineComment
		stateBlockComment
		stateExecutableComment
	)

	var (
		statements []string
		buf        strings.Builder
		state      = stateNormal
		quote      rune
		runes      = []rune(content)
	)
	flush := func() {
		statement := strings.TrimSpace(buf.String())
		if statement != "" {
			statements = append(statements, statement)
		}
		buf.Reset()
	}

	for i := 0; i < len(runes); i++ {
		char := runes[i]
		switch state {
		case stateNormal:
			switch {
			case char == '\'':
				quote, state = char, stateSingleQuote
				buf.WriteRune(char)
			case char == '"':
				quote, state = char, stateDoubleQuote
				buf.WriteRune(char)
			case char == '`':
				state = stateBacktick
				buf.WriteRune(char)
			case char == '-' && i+1 < len(runes) && runes[i+1] == '-' &&
				(i+2 == len(runes) || unicode.IsSpace(runes[i+2])):
				state = stateLineComment
				i++
				buf.WriteRune(' ')
			case char == '#':
				state = stateLineComment
				buf.WriteRune(' ')
			case char == '/' && i+1 < len(runes) && runes[i+1] == '*':
				if i+2 < len(runes) && runes[i+2] == '!' {
					// MySQL 可执行注释 /*!40101 ... */ 需要原样保留交给服务端解释。
					state = stateExecutableComment
					buf.WriteString("/*!")
					i += 2
					continue
				}
				state = stateBlockComment
				i++
				buf.WriteRune(' ')
			case char == ';':
				flush()
			default:
				buf.WriteRune(char)
			}
		case stateSingleQuote, stateDoubleQuote, stateBacktick:
			buf.WriteRune(char)
			if char == '\\' && state != stateBacktick && i+1 < len(runes) {
				i++
				buf.WriteRune(runes[i])
				continue
			}
			if char == quote || (state == stateBacktick && char == '`') {
				if i+1 < len(runes) && runes[i+1] == char {
					i++
					buf.WriteRune(runes[i])
					continue
				}
				state = stateNormal
			}
		case stateLineComment:
			if char == '\n' || char == '\r' {
				state = stateNormal
				buf.WriteRune('\n')
			}
		case stateBlockComment:
			if char == '*' && i+1 < len(runes) && runes[i+1] == '/' {
				state = stateNormal
				i++
				buf.WriteRune(' ')
			}
		case stateExecutableComment:
			if char == '*' && i+1 < len(runes) && runes[i+1] == '/' {
				state = stateNormal
				i++
				buf.WriteRune('*')
				buf.WriteRune('/')
				continue
			}
			buf.WriteRune(char)
		}
	}

	if state == stateSingleQuote || state == stateDoubleQuote || state == stateBacktick ||
		state == stateBlockComment || state == stateExecutableComment {
		return nil, fmt.Errorf("SQL 未正常结束：字符串或块注释缺少闭合符号")
	}
	flush()
	return statements, nil
}
