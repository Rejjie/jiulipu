// Package migrations 内嵌数据库迁移脚本，使二进制无需依赖脚本文件路径即可建表。
package migrations

import _ "embed"

// InitUp 000001 初始表结构（up）。
//
//go:embed 000001_init.up.sql
var InitUp string
