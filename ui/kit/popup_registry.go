//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// popup_registry.go — F4 弹层登记表（stage 2 基座件）。
//
// 每个打开的弹层用稳定 id 登记一条 PopupEntry（锚点/尺寸/placement/内容）。
// 弹层宿主（PopupHost）在窗口/页面根读取本表并按 overlay.Resolve 出流渲染。
// Set/Clear 触发 onChange，宿主据此 SetState 重建 → 开合/过滤变化能实时反映。

import "sync"

// PopupRegistry is a concurrency-safe registry of currently open popups.
type PopupRegistry struct {
	mu       sync.Mutex
	seq      uint64
	order    []string
	m        map[string]PopupEntry
	onChange func()
}

// NewPopupRegistry builds an empty registry.
func NewPopupRegistry() *PopupRegistry {
	return &PopupRegistry{m: map[string]PopupEntry{}}
}

// SetOnChange registers the rebuild callback (host wires its SetState here).
func (r *PopupRegistry) SetOnChange(fn func()) {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.onChange = fn
	r.mu.Unlock()
}

// Set inserts/replaces the entry for id and notifies the host.
func (r *PopupRegistry) Set(id string, e PopupEntry) {
	if r == nil || id == "" {
		return
	}
	r.mu.Lock()
	if _, ok := r.m[id]; !ok {
		r.seq++
		r.order = append(r.order, id)
	}
	r.m[id] = e
	cb := r.onChange
	r.mu.Unlock()
	if cb != nil {
		cb()
	}
}

// Clear removes id (no-op if absent) and notifies the host.
func (r *PopupRegistry) Clear(id string) {
	if r == nil || id == "" {
		return
	}
	r.mu.Lock()
	if _, ok := r.m[id]; !ok {
		r.mu.Unlock()
		return
	}
	delete(r.m, id)
	for i, x := range r.order {
		if x == id {
			r.order = append(r.order[:i], r.order[i+1:]...)
			break
		}
	}
	cb := r.onChange
	r.mu.Unlock()
	if cb != nil {
		cb()
	}
}

// Entries returns a stable-ordered snapshot (registration order).
func (r *PopupRegistry) Entries() []PopupEntry {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]PopupEntry, 0, len(r.order))
	for _, id := range r.order {
		if e, ok := r.m[id]; ok {
			e.ID = id
			out = append(out, e)
		}
	}
	return out
}

// Len returns the number of open popups.
func (r *PopupRegistry) Len() int {
	if r == nil {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.m)
}
