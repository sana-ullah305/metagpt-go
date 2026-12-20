package action

import "sync"

// ActionOutClsRegistry dedupes output schemas/classes by a generated key.
// In Python this memoizes dynamically-created Pydantic models; in Go we keep a
// lightweight registry for parity and future extension.
var (
	actionOutClsMu  sync.Mutex
	actionOutClsReg = map[string]any{}
)

func RegisterActionOutCls(key string, v any) any {
	actionOutClsMu.Lock()
	defer actionOutClsMu.Unlock()
	if existing, ok := actionOutClsReg[key]; ok {
		return existing
	}
	actionOutClsReg[key] = v
	return v
}

func GetActionOutCls(key string) (any, bool) {
	actionOutClsMu.Lock()
	defer actionOutClsMu.Unlock()
	v, ok := actionOutClsReg[key]
	return v, ok
}
