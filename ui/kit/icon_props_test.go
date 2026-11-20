package kit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type iconCase struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Size     float64 `json:"size"`
	WantEdge float64 `json:"wantEdge"`
	Known    *bool   `json:"known"`
}

func loadIconCases(t *testing.T) []iconCase {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "icon_cases.json"))
	if err != nil {
		t.Skipf("icon cases missing: %v", err)
	}
	var wrap struct {
		Cases []iconCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		t.Fatalf("decode icon cases: %v", err)
	}
	return wrap.Cases
}

func TestIcon_PRD_Props(t *testing.T) {
	for _, c := range loadIconCases(t) {
		p := DefaultIconProps(c.Name)
		if c.Size != 0 {
			p.Size, p.SizeSet = c.Size, true
		}
		if c.WantEdge != 0 && ResolveIconSize(p) != c.WantEdge {
			t.Errorf("%s: edge=%v want %v", c.ID, ResolveIconSize(p), c.WantEdge)
		}
		if c.Known != nil {
			in := NewIcon(c.Name)
			if in.Known() != *c.Known {
				t.Errorf("%s: known=%v want %v", c.ID, in.Known(), *c.Known)
			}
		}
	}
	if ResolveIconSize(DefaultIconProps("check")) != DefaultIconSize {
		t.Errorf("default edge != 16")
	}
}

// ICO-01 (PRD §6.9): default creation never panics; Size 0→default edge,
// Spin false, Rotate 0, Decorative true.
func TestIcon_PRD_ICO01_DefaultCreate(t *testing.T) {
	in := NewIcon("check")
	if in == nil {
		t.Fatal("NewIcon must return an instance")
	}
	if in.EffectiveSize() != DefaultIconSize {
		t.Fatalf("default size = %v, want %v", in.EffectiveSize(), DefaultIconSize)
	}
	p := DefaultIconProps("check")
	if p.Spin || p.Rotate != 0 || !p.Decorative {
		t.Fatalf("defaults: spin=%v rotate=%v decorative=%v", p.Spin, p.Rotate, p.Decorative)
	}
}
