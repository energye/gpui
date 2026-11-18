package kit

import (
	"testing"

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/semantics"
)

func TestDividerIsStateless(t *testing.T) {
	in, node := BuildDivider(scope.DefaultCtx(), DefaultDividerProps())
	if in == nil || node == nil || node.Root == nil {
		t.Fatal("BuildDivider returned nil")
	}
	if in.DirtyClassOf(0) != scope.DirtyNone {
		t.Fatal("zero state bits must be DirtyNone")
	}
	if in.DirtyClassOf(dividerStateProps) != scope.DirtyLayout {
		t.Fatal("props update must classify as layout")
	}
	if in.Role() != semantics.RoleNone {
		t.Fatal("decorative divider must not expose a role")
	}
	if in.SemanticsNode() != nil {
		t.Fatal("decorative divider must not enter the semantics tree")
	}
	if in.TabStop() {
		t.Fatal("divider must never take Tab")
	}
}

func TestDividerAccessibility(t *testing.T) {
	p := DefaultDividerProps()
	p.AriaLabel = "section break"
	in, _ := BuildDivider(scope.DefaultCtx(), p)
	if in.Role() != semantics.RoleSeparator {
		t.Fatalf("role = %v", in.Role())
	}
	node := in.SemanticsNode()
	if node == nil || node.Role != semantics.RoleSeparator || node.Label != "section break" {
		t.Fatalf("semantics = %+v", node)
	}
}

func TestDividerUpdateLifecycle(t *testing.T) {
	in, node := BuildDivider(scope.DefaultCtx(), DefaultDividerProps())
	first := in.Node()
	if first == nil {
		t.Fatal("node is nil")
	}
	p := DefaultDividerProps()
	p.Children = "Updated"
	p.Variant = DividerDotted
	in.Update(scope.DefaultCtx(), p)
	if in.Node() == first {
		t.Fatal("Update should rebuild the render root")
	}
	in.UpdateCtx(scope.DefaultCtx())
	in.Unmount()
	_ = node
}

func TestDividerSubscribedAspects(t *testing.T) {
	as := DividerSubscribedAspects()
	want := map[scope.Aspect]bool{
		scope.AspectTheme: true,
		scope.AspectSize:  true,
		scope.AspectDir:   true,
	}
	if len(as) != len(want) {
		t.Fatalf("aspects = %v", as)
	}
	for _, a := range as {
		if !want[a] {
			t.Fatalf("unexpected aspect %v", a)
		}
	}
}
