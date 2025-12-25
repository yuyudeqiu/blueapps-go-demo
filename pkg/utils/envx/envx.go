// Package envx 提供环境变量相关工具
package envx

import (
	"fmt"
	"os"
)

// Get 读取环境变量，支持默认值
func Get(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

// MustGet 读取环境变量，若不存在则 panic
func MustGet(key string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	panic(fmt.Sprintf("required environment variable %s unset", key))
}

// GetBool 读取环境变量，并自动转换为 bool 类型
// true: 1, t, T, TRUE, true, True
// false: 0, f, F, FALSE, false, False
// 其他情况返回 false
func GetBool(key string) bool {
	value, ok := os.LookupEnv(key)
	if !ok {
		return false
	}

	switch value {
	case "1", "t", "T", "TRUE", "true", "True":
		return true
	default:
		return false
	}
}
