//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import "testing"

func TestStatisticTimerNeedsTicker(t *testing.T) {
	if !statisticTimerNeedsTicker(StatisticTimerProps{Type: StatisticTypeCountup}, false) {
		t.Fatal("countup running must need ticker")
	}
	if !statisticTimerNeedsTicker(StatisticTimerProps{}, false) {
		t.Fatal("countdown running must need ticker")
	}
	if statisticTimerNeedsTicker(StatisticTimerProps{}, true) {
		t.Fatal("finished countdown must stop ticker")
	}
	if statisticTimerNeedsTicker(StatisticTimerProps{RunningSet: true, Running: false}, false) {
		t.Fatal("RunningSet=false must freeze")
	}
}

func TestStatisticTimerCountupTicks(t *testing.T) {
	s := &statisticTimerState{
		remainMs: 0,
		props:    StatisticTimerProps{Type: StatisticTypeCountup, ValueMs: 0},
	}
	tk := &statisticTicker{state: s}
	if !tk.Tick(1.0) {
		t.Fatal("countup ticker must keep running")
	}
	if s.remainMs != 1000 {
		t.Fatalf("countup remainMs = %v, want 1000", s.remainMs)
	}
}
