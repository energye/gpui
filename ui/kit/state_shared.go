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

// state_shared.go — 实例态 Mount/Dispose 的共用样板（锁内 ctx 快照、
// 窗口 ticker 注销）。

import (
	"sync"

	"github.com/energye/gpui/ui/scheduler"
)

// mountStateLocked snapshots ctx under the instance mutex and marks mounted.
func mountStateLocked(ctx ScopeCtx, mu *sync.Mutex, dst *ScopeCtx, mounted *bool) {
	mu.Lock()
	defer mu.Unlock()
	*dst = ctx.Normalize()
	*mounted = true
}

// removeStateTicker detaches a state-owned window ticker, if any.
func removeStateTicker(ctx BuildContext, ticker scheduler.Ticker) {
	if ticker == nil {
		return
	}
	if ctx != nil && ctx.Window() != nil {
		ctx.Window().RemoveTicker(ticker)
	}
}
