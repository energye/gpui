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

// notice_fade.go — Message/Notification 共用的通知栈 enter/leave 淡出骨架。
// 官方 message-fade/notification-fade：motionDurationMid 内 opacity 0↔1；
// 离场条目按原栈槽位留 ghost 淡出，宿主只保留 payload 与绘制。

// noticeFadeStack tracks live fade phases + leaving ghosts for one notice host.
type noticeFadeStack[T any] struct {
	phases map[uint64]float64
	live   map[uint64]T
	order  []uint64
	ghosts []noticeFadeGhost[T]
}

// noticeFadeGhost is one leaving entry fading at its old stack slot.
type noticeFadeGhost[T any] struct {
	id     uint64
	data   T
	slot   int
	phase  float64
	startA float64
}

func (s *noticeFadeStack[T]) ensure() {
	if s.phases == nil {
		s.phases = map[uint64]float64{}
	}
	if s.live == nil {
		s.live = map[uint64]T{}
	}
}

// Sync diffs the new live set against the previous one: new ids enter at 0,
// disappeared ids leave as ghosts at their previous stack slot.
func (s *noticeFadeStack[T]) Sync(live map[uint64]T, order []uint64, motionOn bool) {
	s.ensure()
	if !motionOn {
		s.phases = make(map[uint64]float64, len(order))
		for _, id := range order {
			s.phases[id] = 1
		}
		s.ghosts = nil
		s.live = live
		s.order = order
		return
	}
	// 重新出现的条目取消其离场 ghost（官方 CSSMotion 重入语义）。
	kept := s.ghosts[:0]
	for _, g := range s.ghosts {
		if _, ok := live[g.id]; !ok {
			kept = append(kept, g)
		}
	}
	s.ghosts = kept
	for _, id := range order {
		if _, ok := s.phases[id]; !ok {
			s.phases[id] = 0
		}
	}
	for i, id := range s.order {
		if _, ok := live[id]; ok {
			continue
		}
		alpha := s.phases[id]
		if alpha <= 0 {
			alpha = 1
		}
		s.ghosts = append(s.ghosts, noticeFadeGhost[T]{
			id: id, data: s.live[id], slot: len(s.order) - 1 - i, phase: 0, startA: alpha,
		})
		delete(s.phases, id)
	}
	s.live = live
	s.order = order
}

// FadeAlpha returns the live entry opacity (motion off = 1).
func (s *noticeFadeStack[T]) FadeAlpha(id uint64, motionOn bool) float64 {
	if !motionOn {
		return 1
	}
	if p, ok := s.phases[id]; ok {
		return p
	}
	return 1
}

// Settle marks all current entries as fully entered and drops ghosts.
func (s *noticeFadeStack[T]) Settle() {
	for id := range s.phases {
		s.phases[id] = 1
	}
	s.ghosts = nil
}

// Animating reports whether any enter/leave fade is still in flight.
func (s *noticeFadeStack[T]) Animating(motionOn bool) bool {
	if !motionOn {
		return false
	}
	for _, p := range s.phases {
		if p < 1 {
			return true
		}
	}
	return len(s.ghosts) > 0
}

// Advance steps enter/leave fades（官方 motionDurationMid）.
func (s *noticeFadeStack[T]) Advance(dt, dur float64, motionOn bool) bool {
	if !motionOn {
		s.Settle()
		return false
	}
	if dur <= 0 {
		dur = 0.2
	}
	step := dt / dur
	for id, p := range s.phases {
		if p < 1 {
			p += step
			if p >= 1 {
				p = 1
			}
			s.phases[id] = p
		}
	}
	if len(s.ghosts) > 0 {
		kept := s.ghosts[:0]
		for _, g := range s.ghosts {
			g.phase += step
			if g.phase < 1 {
				kept = append(kept, g)
			}
		}
		s.ghosts = kept
	}
	return s.Animating(motionOn)
}

// Ghosts exposes the leaving entries in slot order.
func (s *noticeFadeStack[T]) Ghosts() []noticeFadeGhost[T] { return s.ghosts }

// Order exposes the live stack order (oldest first).
func (s *noticeFadeStack[T]) Order() []uint64 { return s.order }

// GhostCount reports the number of leaving entries.
func (s *noticeFadeStack[T]) GhostCount() int { return len(s.ghosts) }
