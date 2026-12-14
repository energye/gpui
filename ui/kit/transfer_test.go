package kit

import (
	"fmt"
	"testing"
)

func transferItems(n int) []TransferItem {
	out := make([]TransferItem, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, TransferItem{Key: fmt.Sprint(i), Title: fmt.Sprintf("content%d", i+1), Description: fmt.Sprintf("desc %d", i+1)})
	}
	return out
}

func newTransferState(p TransferProps) *transferState {
	s := &transferState{props: p}
	s.init()
	return s
}

// TestTransferMove pins target membership moves + callbacks.
func TestTransferMove(t *testing.T) {
	var next []string
	var dirSeen string
	p := DefaultTransferProps()
	p.DataSource = transferItems(20)
	p.DefaultTargetKeys = []string{"10", "11", "12", "13", "14", "15", "16", "17", "18", "19"}
	p.OnChange = func(n []string, dir string, keys []string) { next, dirSeen = append([]string{}, n...), dir }
	s := newTransferState(p)
	if s.LeftCountHelper() != 10 {
		_ = s
	}
	c := &TransferController{state: s}
	if c.LeftCount() != 10 || c.RightCount() != 10 {
		t.Fatalf("counts = %d/%d", c.LeftCount(), c.RightCount())
	}
	s.toggleSelect("left", "0", true)
	s.toggleSelect("left", "1", true)
	s.move("right")
	if len(next) != 12 {
		t.Fatalf("next target = %v", next)
	}
	if dirSeen != "right" {
		t.Fatalf("direction = %q", dirSeen)
	}
	if c.RightCount() != 12 || c.LeftCount() != 8 || c.MoveCount() != 1 {
		t.Fatalf("after move counts=%d/%d move=%d", c.LeftCount(), c.RightCount(), c.MoveCount())
	}
	// 回到左侧。
	s.toggleSelect("right", "0", true)
	s.move("left")
	if c.RightCount() != 11 {
		t.Fatalf("after left move right=%d", c.RightCount())
	}
}

func (s *transferState) LeftCountHelper() int { return (&TransferController{state: s}).LeftCount() }

// TestTransferSearchPaginationSelectAll pins filtering/pagination/select-all.
func TestTransferSearchPaginationSelectAll(t *testing.T) {
	p := DefaultTransferProps()
	p.DataSource = transferItems(20)
	s := newTransferState(p)
	s.leftSearch = "content1"
	if got := len(s.filtered("left")); got != 11 { // content1 + content10..19（20 内 content1x 共 11 个）
		t.Fatalf("filtered = %d, want 11", got)
	}
	s.leftSearch = ""
	p.Pagination = true
	p.PageSize = 10
	s.props = p
	if got := len(s.visibleItems("left")); got != 10 {
		t.Fatalf("page1 items = %d", got)
	}
	s.setPage("left", 2)
	if got := len(s.visibleItems("left")); got != 10 {
		t.Fatalf("page2 items = %d", got)
	}
	// 全选当前过滤/分页外（官方 selectAll 作用于 filtered 列表）。
	s.setPage("left", 1)
	s.toggleAll("left", true)
	checked, ind := s.headerState("left")
	if !checked || ind {
		t.Fatalf("select all state = %v/%v", checked, ind)
	}
	if got := len(s.sideSelected("left")); got != 20 {
		t.Fatalf("selected = %d, want 20 (filtered all)", got)
	}
}

// TestTransferDisabledSkips pins disabled item no-op.
func TestTransferDisabledSkips(t *testing.T) {
	p := DefaultTransferProps()
	p.DataSource = []TransferItem{{Key: "0", Title: "a", Disabled: true}, {Key: "1", Title: "b"}}
	s := newTransferState(p)
	s.toggleAll("left", true)
	if got := len(s.sideSelected("left")); got != 1 {
		t.Fatalf("selected = %d, want 1 (disabled skipped)", got)
	}
	s.toggleSelect("left", "0", true)
	if got := len(s.sideSelected("left")); got != 1 {
		t.Fatalf("disabled selected count = %d", got)
	}
}

func TestTransferOperationsAlias(t *testing.T) {
	if got := TransferActions(TransferProps{Operations: []string{"A", "B"}}); len(got) != 2 || got[0] != "A" {
		t.Fatalf("operations alias = %v", got)
	}
	if got := TransferActions(TransferProps{Actions: []string{"X"}, Operations: []string{"A"}}); got[0] != "X" {
		t.Fatalf("actions precedence = %v", got)
	}
}
