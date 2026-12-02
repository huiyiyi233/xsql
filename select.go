package xsql

import (
	"context"
	"strings"
	"time"
)

// Select 执行查询并返回多个结果
func (db *DB) Select(dest any, query string, args ...any) error {
	start := time.Now()
	err := db.DB.Select(dest, query, args...)
	db.logSQL(query, args, start, err)
	return err
}

// SelectContext 执行查询并返回多个结果
func (db *DB) SelectContext(ctx context.Context, dest any, query string, args ...any) error {
	start := time.Now()
	err := db.DB.SelectContext(ctx, dest, query, args...)
	db.logSQL(query, args, start, err)
	return err
}

// Select 执行查询并返回多个结果
func (t *Tx) Select(dest any, query string, args ...any) error {
	start := time.Now()
	err := t.Tx.Select(dest, query, args...)
	t.logSQL(query, args, start, err)
	return err
}

// SelectContext 执行查询并返回多个结果
func (t *Tx) SelectContext(ctx context.Context, dest any, query string, args ...any) error {
	start := time.Now()
	err := t.Tx.SelectContext(ctx, dest, query, args...)
	t.logSQL(query, args, start, err)
	return err
}

// ReplaceSelectStar 将 SQL 中的第一个 * 替换为 fields。
// 调用方保证仅在需要替换 SELECT * 字段时调用，函数不做 SQL 形态校验。
func ReplaceSelectStar(sqlStr, fields string) string {
	before, after, ok := strings.Cut(sqlStr, "*")
	if !ok {
		return sqlStr
	}
	return before + fields + after
}

// ResolveFields 返回逗号拼接的字段列表，未指定字段时返回默认值 defaultFields
func ResolveFields(defaultFields string, fields ...string) string {
	if len(fields) == 0 {
		return defaultFields
	}
	return strings.Join(fields, ",")
}
