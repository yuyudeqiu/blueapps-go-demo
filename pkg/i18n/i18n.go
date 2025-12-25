// Package i18n provide i18n (Internationalization) support
package i18n

import (
	"context"
	"net/http"
	"strings"

	"bk.tencent.com/golang-demo/pkg/common"
)

// GetLangFromCookie 从 Cookie 中获取语言版本
func GetLangFromCookie(ck *http.Cookie) Lang {
	if ck == nil {
		return LangDefault
	}

	// 忽略大小写匹配，检查是否为受支持的语言
	if lang, ok := langMap[strings.ToLower(ck.Value)]; ok {
		return lang
	}
	return LangDefault
}

// GetLangCookieValue 获取语言版本 Cookie 值
func GetLangCookieValue(lang Lang) string {
	switch lang {
	case LangZH:
		return CookieValueZH
	case LangEN:
		return CookieValueEN
	}
	return CookieValueEN
}

// T 获取国际化翻译文本
func T(ctx context.Context, msgID string) string {
	return TranslateWithLang(msgID, GetLangFromContext(ctx))
}

// GetLangFromContext 从 Context 中获取语言版本
func GetLangFromContext(ctx context.Context) Lang {
	if lang, ok := ctx.Value(common.UserLangCtxKey).(Lang); ok {
		return lang
	}
	return LangDefault
}

// TranslateWithLang 获取国际化文本
func TranslateWithLang(msgID string, lang Lang) string {
	// 默认情况下直接返回 ID
	if lang == LangDefault {
		return msgID
	}
	if m, ok := i18nMsgMap[msgID]; ok {
		// 特殊忽略占位符的情况
		if ms, ok := m[lang]; ok && ms != Placeholder {
			return ms
		}
	}
	// 找不到时返回传入的 ID 值
	return msgID
}
