// Package account 提供不同版本的用户认证后端
package account

// GetAuthBackends 获取需要的 AuthBackend
func GetAuthBackends(authTypes []string) []AuthBackend {
	if len(authTypes) == 0 {
		panic("at least one auth type is required")
	}

	funcMap := map[string]func() AuthBackend{
		bkTicketAuthBackendName: NewBkTicketAuthBackend,
		bkTokenAuthBackendName:  NewBkTokenAuthBackend,
		taihuAuthBackendName:    NewTaihuAuthBackend,
	}

	var backends []AuthBackend
	for _, authType := range authTypes {
		fn, ok := funcMap[authType]
		if !ok {
			panic("unsupported auth type: " + authType)
		}
		backends = append(backends, fn())
	}
	return backends
}
