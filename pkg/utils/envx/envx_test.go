package envx_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"bk.tencent.com/golang-demo/pkg/utils/envx"
)

// 不存在的环境变量
func TestGetNotExists(t *testing.T) {
	ret := envx.Get("NOT_EXISTS_ENV_KEY", "ENV_VAL")
	assert.Equal(t, "ENV_VAL", ret)
}

// 已存在的环境变量
func TestGetExists(t *testing.T) {
	ret := envx.Get("PATH", "")
	assert.NotEqual(t, "", ret)
}

// 不存在的环境变量
func TestMustGetNotExists(t *testing.T) {
	defer func() {
		assert.Equal(t, "required environment variable NOT_EXISTS_ENV_KEY unset", recover())
	}()

	_ = envx.MustGet("NOT_EXISTS_ENV_KEY")
}

// 已存在的环境变量
func TestMustGetExists(t *testing.T) {
	ret := envx.MustGet("PATH")
	assert.NotEqual(t, "", ret)
}

// 测试 GetBool 函数（True 场景）
func TestGetBoolTrueCase(t *testing.T) {
	tests := []struct {
		key   string
		value string
	}{
		{"TRUE_1", "1"},
		{"TRUE_2", "t"},
		{"TRUE_3", "T"},
		{"TRUE_4", "true"},
		{"TRUE_5", "TRUE"},
		{"TRUE_6", "True"},
	}
	for _, tt := range tests {
		_ = os.Setenv(tt.key, tt.value)
		ret := envx.GetBool(tt.key)
		assert.True(t, ret)
	}
}

// 测试 GetBool 函数（False 场景）
func TestGetBoolFalseCase(t *testing.T) {
	tests := []struct {
		key   string
		value string
	}{
		{"FALSE_0", ""},
		{"FALSE_1", "0"},
		{"FALSE_2", "f"},
		{"FALSE_3", "F"},
		{"FALSE_4", "false"},
		{"FALSE_5", "FALSE"},
		{"FALSE_6", "False"},
	}
	for _, tt := range tests {
		_ = os.Setenv(tt.key, tt.value)
		ret := envx.GetBool(tt.key)
		assert.False(t, ret)
	}
}

// 测试 GetBool 函数（不存在的环境变量 -> false）
func TestGetBoolNotExistKey(t *testing.T) {
	ret := envx.GetBool("NOT_EXISTS_KEY")
	assert.False(t, ret)
}
